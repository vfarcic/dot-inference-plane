import { useState, useEffect, useCallback } from 'react';
import { apiFetch } from '@/api/client';
import type { Cluster } from '@/types/cluster';

export function useClusters() {
  const [clusters, setClusters] = useState<Cluster[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const fetchClusters = useCallback(() => {
    setLoading(true);
    setError(null);
    apiFetch<Cluster[]>('/clusters')
      .then((data) => setClusters(data))
      .catch((err) => setError(err.message))
      .finally(() => setLoading(false));
  }, []);

  useEffect(() => {
    fetchClusters();
  }, [fetchClusters]);

  return { clusters, loading, error, refetch: fetchClusters };
}
