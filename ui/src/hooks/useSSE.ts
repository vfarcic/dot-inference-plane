import { useEffect, useRef } from 'react';

interface UseSSEOptions {
  onEvent: (eventType: string, data: unknown) => void;
}

export function useSSE({ onEvent }: UseSSEOptions) {
  const onEventRef = useRef(onEvent);
  onEventRef.current = onEvent;

  useEffect(() => {
    const token = sessionStorage.getItem('token');
    if (!token) return;

    let retryDelay = 1000;
    let es: EventSource | null = null;
    let cancelled = false;

    function connect() {
      if (cancelled) return;

      es = new EventSource(`/api/v1/events?token=${encodeURIComponent(token!)}`);

      es.onopen = () => {
        retryDelay = 1000;
      };

      es.addEventListener('cluster', (e) => {
        try {
          const data = JSON.parse(e.data);
          onEventRef.current('cluster', data);
        } catch {
          // ignore parse errors
        }
      });

      es.addEventListener('provider', (e) => {
        try {
          const data = JSON.parse(e.data);
          onEventRef.current('provider', data);
        } catch {
          // ignore parse errors
        }
      });

      es.addEventListener('model', (e) => {
        try {
          const data = JSON.parse(e.data);
          onEventRef.current('model', data);
        } catch {
          // ignore parse errors
        }
      });

      es.onerror = () => {
        es?.close();
        if (!cancelled) {
          setTimeout(connect, retryDelay);
          retryDelay = Math.min(retryDelay * 2, 30000);
        }
      };
    }

    connect();

    return () => {
      cancelled = true;
      es?.close();
    };
  }, []);
}
