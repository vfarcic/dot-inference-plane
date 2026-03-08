import { useState, useEffect, useCallback } from 'react';
import { apiFetch } from '@/api/client';
import type { DeployedModel } from '@/types/model';

export function useModels() {
  const [models, setModels] = useState<DeployedModel[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const fetchModels = useCallback(() => {
    setLoading(true);
    setError(null);
    apiFetch<DeployedModel[]>('/models')
      .then((data) => setModels(data))
      .catch((err) => setError(err.message))
      .finally(() => setLoading(false));
  }, []);

  useEffect(() => {
    fetchModels();
  }, [fetchModels]);

  return { models, loading, error, refetch: fetchModels };
}
