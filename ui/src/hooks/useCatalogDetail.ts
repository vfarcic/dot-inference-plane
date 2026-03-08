import { useState, useEffect } from 'react';
import { apiFetch } from '@/api/client';
import type { ModelDetail } from '@/types/catalog';

export function useCatalogDetail(id: string) {
  const [detail, setDetail] = useState<ModelDetail | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!id) return;
    setLoading(true);
    setError(null);
    apiFetch<ModelDetail>(`/catalog/${id}`)
      .then(setDetail)
      .catch((err) => setError(err.message))
      .finally(() => setLoading(false));
  }, [id]);

  return { detail, loading, error };
}
