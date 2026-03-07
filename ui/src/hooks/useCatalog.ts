import { useState, useEffect } from 'react';
import { apiFetch } from '@/api/client';
import type { Model } from '@/types/catalog';

export function useCatalog() {
  const [models, setModels] = useState<Model[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    apiFetch<Model[]>('/catalog')
      .then(setModels)
      .catch((err) => setError(err.message))
      .finally(() => setLoading(false));
  }, []);

  return { models, loading, error };
}
