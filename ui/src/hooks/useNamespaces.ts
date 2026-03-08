import { useState, useEffect } from 'react';
import { apiFetch } from '@/api/client';

export function useNamespaces() {
  const [namespaces, setNamespaces] = useState<string[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    setLoading(true);
    setError(null);
    apiFetch<string[]>('/namespaces')
      .then(setNamespaces)
      .catch((err) => setError(err.message))
      .finally(() => setLoading(false));
  }, []);

  return { namespaces, loading, error };
}
