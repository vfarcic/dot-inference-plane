import { useState, useEffect, useCallback } from 'react';
import { apiFetch } from '@/api/client';
import type { Model, CatalogResponse } from '@/types/catalog';

interface UseCatalogParams {
  search?: string;
  sort?: string;
  limit?: number;
  offset?: number;
  filter?: string;
}

export function useCatalog(params: UseCatalogParams = {}) {
  const { search = '', sort = 'trendingScore', limit = 20, offset = 0, filter = '' } = params;
  const [models, setModels] = useState<Model[]>([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const fetchCatalog = useCallback(() => {
    setLoading(true);
    setError(null);

    const qs = new URLSearchParams();
    if (search) qs.set('search', search);
    if (sort) qs.set('sort', sort);
    if (filter) qs.set('filter', filter);
    qs.set('limit', String(limit));
    qs.set('offset', String(offset));

    apiFetch<CatalogResponse>(`/catalog?${qs.toString()}`)
      .then((data) => {
        setModels(data.models);
        setTotal(data.total);
      })
      .catch((err) => setError(err.message))
      .finally(() => setLoading(false));
  }, [search, sort, limit, offset, filter]);

  useEffect(() => {
    fetchCatalog();
  }, [fetchCatalog]);

  return { models, total, loading, error };
}
