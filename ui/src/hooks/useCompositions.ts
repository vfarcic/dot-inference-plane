import { useState, useEffect } from 'react';
import { apiFetch } from '@/api/client';

export function useCompositions(group: string, version: string, kind: string) {
  const [compositions, setCompositions] = useState<string[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    setLoading(true);
    setError(null);
    apiFetch<string[]>(`/compositions/${group}/${version}/${kind}`)
      .then(setCompositions)
      .catch((err) => setError(err.message))
      .finally(() => setLoading(false));
  }, [group, version, kind]);

  return { compositions, loading, error };
}
