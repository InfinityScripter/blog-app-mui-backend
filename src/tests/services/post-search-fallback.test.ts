import '@jest/globals';
import User from '@/src/models/User';
import { Post } from '@/src/models/Post';
import { postService } from '@/src/services/post';

const mockClient = {
  search: jest.fn(),
  index: jest.fn(),
  delete: jest.fn(),
  indices: { exists: jest.fn() },
};

jest.mock('@opensearch-project/opensearch', () => ({ Client: jest.fn(() => mockClient) }));

process.env.OPENSEARCH_URL = 'http://opensearch.test:9200';

describe('postService.searchPosts with OpenSearch', () => {
  let warn: jest.SpyInstance;
  let older: Post;
  let newer: Post;

  beforeEach(async () => {
    mockClient.indices.exists.mockResolvedValue({ body: true });
    mockClient.index.mockResolvedValue({});
    mockClient.delete.mockResolvedValue({});
    warn = jest.spyOn(console, 'warn').mockImplementation(() => {});
    await User.create({ _id: 'owner', name: 'O', email: 'o@e.com', passwordHash: 'x' });
    older = await Post.create({
      title: 'Older',
      userId: 'owner',
      publish: 'published',
      author: { name: 'O' },
    });
    newer = await Post.create({
      title: 'Newer',
      userId: 'owner',
      publish: 'published',
      author: { name: 'O' },
    });
  });

  afterEach(() => {
    warn.mockRestore();
    jest.clearAllMocks();
  });

  it('OpenSearch down → Postgres title search, error logged', async () => {
    mockClient.search.mockRejectedValue(new Error('ECONNREFUSED'));
    const results = await postService.searchPosts({ query: 'newer' });
    expect(results.map((p) => p.title)).toEqual(['Newer']);
    expect(warn).toHaveBeenCalledWith(
      '[post-search] OpenSearch failed, falling back to Postgres',
      'Error: ECONNREFUSED'
    );
  });

  it('OpenSearch up → posts hydrated from Postgres in the ranked order', async () => {
    mockClient.search.mockResolvedValue({
      body: { hits: { hits: [{ _id: older.id }, { _id: newer.id }, { _id: 'gone' }] } },
    });
    const results = await postService.searchPosts({ query: 'x' });
    expect(results.map((p) => p.title)).toEqual(['Older', 'Newer']);
    expect(await postService.searchPosts({ query: 'x', dashboard: true, userId: 'other' })).toEqual(
      []
    );
    expect(mockClient.search).toHaveBeenCalledWith(
      expect.objectContaining({ index: 'posts', body: expect.objectContaining({ size: 50 }) })
    );
    expect(warn).not.toHaveBeenCalled();
  });

  it('a stale index hit for an unpublished post is filtered out on hydration', async () => {
    mockClient.index.mockRejectedValue(new Error('index down'));
    await postService.setPublish('owner', older.id, 'draft');
    mockClient.search.mockResolvedValue({ body: { hits: { hits: [{ _id: older.id }] } } });
    expect(await postService.searchPosts({ query: 'older' })).toEqual([]);
  });

  it('save syncs the document; an indexing failure does not break the Postgres write', async () => {
    expect(mockClient.index).toHaveBeenCalledWith({
      index: 'posts',
      id: newer.id,
      body: expect.objectContaining({
        title: 'Newer',
        published: true,
        authorId: 'owner',
        lang: 'ru',
      }),
      refresh: 'wait_for',
    });

    mockClient.index.mockRejectedValue(new Error('boom'));
    const post = await Post.create({ title: 'Saved', userId: 'owner', author: { name: 'O' } });
    expect(await Post.findById(post.id)).not.toBeNull();
    expect(warn).toHaveBeenCalledWith('[opensearch] index failed for post', post.id, 'Error: boom');
  });

  it('delete removes the document; a missing document is not an error', async () => {
    mockClient.delete.mockRejectedValue(Object.assign(new Error('missing'), { statusCode: 404 }));
    await Post.findByIdAndDelete(older.id);
    expect(await Post.findById(older.id)).toBeNull();
    expect(mockClient.delete).toHaveBeenCalledWith({
      index: 'posts',
      id: older.id,
      refresh: 'wait_for',
    });
    expect(warn).not.toHaveBeenCalled();
  });
});
