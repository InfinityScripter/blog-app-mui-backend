import type { Indices_Create_RequestBody } from '@opensearch-project/opensearch/api';
import type { TextProperty } from '@opensearch-project/opensearch/api/_types/_common.mapping';

import { Client } from '@opensearch-project/opensearch';

export const POSTS_INDEX = 'posts';

const textField: TextProperty = {
  type: 'text',
  analyzer: 'russian',
  fields: { en: { type: 'text', analyzer: 'english' } },
};

export const postsIndexBody: Indices_Create_RequestBody = {
  settings: { index: { number_of_shards: 1, number_of_replicas: 0 } },
  mappings: {
    properties: {
      title: textField,
      content: textField,
      tags: { type: 'keyword' },
      lang: { type: 'keyword' },
      published: { type: 'boolean' },
      authorId: { type: 'keyword' },
      createdAt: { type: 'date' },
    },
  },
};

export interface IndexablePost {
  id: string;
  title: string;
  content: string;
  tags: string[];
  publish: 'draft' | 'published';
  userId: string;
  createdAt?: Date;
}

let client: Client | undefined;

/** null when OPENSEARCH_URL is unset — search then stays on Postgres. */
export function getSearchClient(): Client | null {
  const node = process.env.OPENSEARCH_URL;
  if (!node) return null;
  client ??= new Client({ node, requestTimeout: 2000, maxRetries: 0 });
  return client;
}

let indexReady: Promise<void> | undefined;

/** Creates the `posts` index with its mapping once per process. */
export function ensurePostsIndex(search: Client): Promise<void> {
  indexReady ??= (async () => {
    const exists = await search.indices.exists({ index: POSTS_INDEX });
    if (!exists.body) {
      await search.indices.create({ index: POSTS_INDEX, body: postsIndexBody });
    }
  })().catch((error) => {
    indexReady = undefined;
    throw error;
  });
  return indexReady;
}

export function toPostDocument(post: IndexablePost) {
  return {
    title: post.title,
    content: post.content
      .replace(/<[^>]*>/g, ' ')
      .replace(/\s+/g, ' ')
      .trim(),
    tags: post.tags,
    lang: 'ru',
    published: post.publish === 'published',
    authorId: post.userId,
    createdAt: post.createdAt,
  };
}

/** Best-effort: the Postgres write is the source of truth, so failures are logged, not thrown. */
export async function indexPost(post: IndexablePost) {
  try {
    const search = getSearchClient();
    if (!search) return;
    await ensurePostsIndex(search);
    await search.index({
      index: POSTS_INDEX,
      id: post.id,
      body: toPostDocument(post),
      refresh: 'wait_for',
    });
  } catch (error) {
    console.warn('[opensearch] index failed for post', post.id, String(error));
  }
}

export async function removePostFromIndex(id: string) {
  try {
    const search = getSearchClient();
    if (!search) return;
    await search.delete({ index: POSTS_INDEX, id, refresh: 'wait_for' });
  } catch (error) {
    if ((error as { statusCode?: number }).statusCode === 404) return;
    console.warn('[opensearch] delete failed for post', id, String(error));
  }
}
