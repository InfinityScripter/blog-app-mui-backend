import type { IPost } from '@/src/models/Post';

import '@jest/globals';
import User from '@/src/models/User';
import { Post } from '@/src/models/Post';
import { postService } from '@/src/services/post';
import { toPostDocument } from '@/src/lib/opensearch';

// Live-node test. Runs only with OPENSEARCH_TEST_URL (e.g. http://localhost:9200
// from `docker compose up -d`); otherwise skipped. Posts are removed afterwards.
const liveUrl = process.env.OPENSEARCH_TEST_URL;
const describeLive = liveUrl ? describe : describe.skip;

describeLive(
  `OpenSearch live search (${liveUrl ?? 'skipped: OPENSEARCH_TEST_URL is not set'})`,
  () => {
    const created: string[] = [];

    async function createPost(data: Partial<IPost>) {
      const post = await Post.create({ userId: 'os-owner', author: { name: 'O' }, ...data });
      created.push(post.id);
      return post;
    }

    beforeAll(() => {
      process.env.OPENSEARCH_URL = liveUrl;
    });

    afterAll(async () => {
      await Promise.all(created.map((id) => Post.findByIdAndDelete(id)));
      delete process.env.OPENSEARCH_URL;
    });

    beforeEach(async () => {
      await User.create({ _id: 'os-owner', name: 'O', email: 'os@e.com', passwordHash: 'x' });
    });

    it('finds a published post by a stemmed word from its HTML body', async () => {
      const marker = `os${Date.now()}`;
      await createPost({
        title: `${marker} про железо`,
        content: `<p>Обзор <b>квантовых компьютеров</b> ${marker}</p>`,
        publish: 'published',
      });
      await createPost({
        title: `${marker} черновик`,
        content: `компьютер ${marker}`,
        publish: 'draft',
      });

      const results = await postService.searchPosts({ query: `компьютер ${marker}` });
      expect(results.map((p) => p.title)).toEqual([`${marker} про железо`]);

      const own = await postService.searchPosts({
        query: marker,
        dashboard: true,
        userId: 'os-owner',
      });
      expect(own.map((p) => p.publish).sort()).toEqual(['draft', 'published']);
    });

    it('strips HTML before indexing', () => {
      const doc = toPostDocument({
        id: '1',
        title: 't',
        content: '<p>a  <b>b</b></p>',
        tags: [],
        publish: 'draft',
        userId: 'u',
      });
      expect(doc.content).toBe('a b');
    });
  }
);
