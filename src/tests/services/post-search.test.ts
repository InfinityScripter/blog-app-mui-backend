import '@jest/globals';
import { buildPostSearchBody, SEARCH_RESULTS_LIMIT } from '@/src/services/post-search';

describe('buildPostSearchBody', () => {
  it('public mode: multi_match over title/content, published filter, relevance sort', () => {
    const body = buildPostSearchBody({ query: '  нейросети ' });
    expect(body).toEqual({
      size: SEARCH_RESULTS_LIMIT,
      _source: false,
      query: {
        bool: {
          must: [
            {
              multi_match: {
                query: 'нейросети',
                fields: ['title^3', 'title.en^3', 'content', 'content.en'],
                fuzziness: 'AUTO',
              },
            },
          ],
          filter: [{ term: { published: true } }],
        },
      },
      sort: ['_score', { createdAt: { order: 'desc' } }],
    });
  });

  it('dashboard mode: scopes to the author instead of published', () => {
    const body = buildPostSearchBody({ query: 'x', dashboard: true, userId: 'owner' });
    expect(body.query?.bool?.filter).toEqual([{ term: { authorId: 'owner' } }]);
  });

  it('empty query: no must clause, newest first', () => {
    const body = buildPostSearchBody({ query: '   ' });
    expect(body.query?.bool?.must).toEqual([]);
    expect(body.sort).toEqual([{ createdAt: { order: 'desc' } }]);
  });
});
