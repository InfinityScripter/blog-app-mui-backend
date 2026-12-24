import '@jest/globals';
import { indexPost, removePostFromIndex } from '@/src/lib/opensearch';

jest.mock('@opensearch-project/opensearch', () => ({
  Client: jest.fn(() => {
    throw new Error('invalid node');
  }),
}));

describe('OpenSearch client initialization failure', () => {
  it('does not reject indexing or deletion after a database write', async () => {
    process.env.OPENSEARCH_URL = 'invalid';
    const warn = jest.spyOn(console, 'warn').mockImplementation(() => {});
    try {
      await expect(
        indexPost({ id: '1', title: 't', content: '', tags: [], publish: 'draft', userId: 'u' })
      ).resolves.toBeUndefined();
      await expect(removePostFromIndex('1')).resolves.toBeUndefined();
      expect(warn).toHaveBeenCalledTimes(2);
    } finally {
      delete process.env.OPENSEARCH_URL;
      warn.mockRestore();
    }
  });
});
