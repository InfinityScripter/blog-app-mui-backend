#!/usr/bin/env node
// Full reindex of the `posts` table into the OpenSearch `posts` index. Needs
// DATABASE_URL and OPENSEARCH_URL. Drops and recreates the index so a mapping
// change takes effect: node scripts/reindex-posts.mts
import 'dotenv/config';
import pg from 'pg';

import {
  POSTS_INDEX,
  toPostDocument,
  getSearchClient,
  ensurePostsIndex,
} from '../src/lib/opensearch.ts';

const search = getSearchClient();
if (!search) {
  console.error('OPENSEARCH_URL is not set');
  process.exit(1);
}

if (!process.env.DATABASE_URL) {
  console.error('DATABASE_URL is not set');
  process.exit(1);
}

const pool = new pg.Pool({ connectionString: process.env.DATABASE_URL });
const { rows } = await pool.query(
  'SELECT id, title, content, tags, publish, user_id, created_at FROM posts'
);
await pool.end();

await search.indices.delete({ index: POSTS_INDEX }, { ignore: [404] });
await ensurePostsIndex(search);

const body = rows.flatMap((row) => [
  { index: { _index: POSTS_INDEX, _id: row.id } },
  toPostDocument({
    id: row.id,
    title: row.title,
    content: row.content ?? '',
    tags: row.tags ?? [],
    publish: row.publish,
    userId: row.user_id,
    createdAt: row.created_at,
  }),
]);
if (body.length > 0) {
  const result = await search.bulk({ body, refresh: true }, { requestTimeout: 30000 });
  if (result.body.errors) {
    console.error(JSON.stringify(result.body.items.filter((item) => item.index?.error)));
    process.exit(1);
  }
}
console.log(`reindexed ${rows.length} posts`);
