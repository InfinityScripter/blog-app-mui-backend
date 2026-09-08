import type { Search_RequestBody } from '@opensearch-project/opensearch/api';
import type { Hit } from '@opensearch-project/opensearch/api/_types/_core.search';

import { POSTS_INDEX, getSearchClient } from '@/src/lib/opensearch';

/**
 * Кап поисковой выдачи. Без него пустой query возвращал ВСЕ посты — с ростом
 * корпуса это неограниченный ответ на публичном анонимном эндпоинте.
 */
export const SEARCH_RESULTS_LIMIT = 50;

export interface PostSearchParams {
  query?: string;
  dashboard?: boolean;
  userId?: string;
}

export function buildPostSearchBody({
  query,
  dashboard,
  userId,
}: PostSearchParams): Search_RequestBody {
  const clean = (query ?? '').trim();
  const must =
    clean === ''
      ? []
      : [
          {
            multi_match: {
              query: clean,
              fields: ['title^3', 'title.en^3', 'content', 'content.en'],
              fuzziness: 'AUTO',
            },
          },
        ];
  const filter = dashboard ? [{ term: { authorId: userId } }] : [{ term: { published: true } }];
  return {
    size: SEARCH_RESULTS_LIMIT,
    _source: false,
    query: { bool: { must, filter } },
    sort:
      clean === ''
        ? [{ createdAt: { order: 'desc' } }]
        : ['_score', { createdAt: { order: 'desc' } }],
  };
}

/** Ranked post ids from OpenSearch, or null when OPENSEARCH_URL is unset. Throws on failure. */
export async function searchPostIds(params: PostSearchParams): Promise<string[] | null> {
  const search = getSearchClient();
  if (!search) return null;
  const response = await search.search({ index: POSTS_INDEX, body: buildPostSearchBody(params) });
  const { hits }: { hits: Hit[] } = response.body.hits;
  return hits.map((hit) => String(hit._id));
}
