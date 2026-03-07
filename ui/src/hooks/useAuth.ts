import { useState, useCallback } from 'react';
import { apiFetch } from '@/api/client';

export function useAuth() {
  const [isAuthenticated, setIsAuthenticated] = useState(
    () => !!sessionStorage.getItem('token')
  );

  const login = useCallback(async (token: string) => {
    sessionStorage.setItem('token', token);
    try {
      // Validate by calling a protected endpoint
      await apiFetch('/catalog');
      setIsAuthenticated(true);
      return true;
    } catch {
      sessionStorage.removeItem('token');
      setIsAuthenticated(false);
      return false;
    }
  }, []);

  const logout = useCallback(() => {
    sessionStorage.removeItem('token');
    setIsAuthenticated(false);
  }, []);

  return { isAuthenticated, login, logout };
}
