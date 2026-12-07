'use client';

import { useState, useEffect, useCallback, createContext, useContext } from 'react';
import { auth } from '@/lib/api';

const AuthContext = createContext({
  user: null,
  isAuthenticated: false,
  loading: true,
  login: async () => {},
  register: async () => {},
  logout: () => {},
  refreshUser: async () => null,
});

export function AuthProvider({ children }) {
  const [user, setUser] = useState(null);
  const [loading, setLoading] = useState(true);

  const refreshUser = useCallback(async (fallbackUser = null) => {
    if (!auth.isAuthenticated()) {
      setUser(null);
      return null;
    }

    try {
      const profileData = await auth.me();
      const hydrated = profileData?.user || profileData || fallbackUser || { authenticated: true };
      setUser(hydrated);
      return hydrated;
    } catch (err) {
      if (err?.status === 401) {
        setUser(null);
        return null;
      }
      const fallback = fallbackUser || { authenticated: true };
      setUser((prev) => prev || fallback);
      return fallback;
    }
  }, []);

  useEffect(() => {
    let active = true;

    async function hydrate() {
      if (auth.isAuthenticated()) {
        setUser((prev) => prev || { authenticated: true });
        try {
          const profileData = await auth.me();
          if (!active) return;
          setUser(profileData?.user || profileData || { authenticated: true });
        } catch (err) {
          if (!active) return;
          if (err?.status === 401) {
            setUser(null);
          } else {
            setUser((prev) => prev || { authenticated: true });
          }
        }
      }
      if (active) {
        setLoading(false);
      }
    }

    hydrate();

    const handleUnauthorized = () => {
      setUser(null);
    };

    window.addEventListener('auth:unauthorized', handleUnauthorized);
    return () => {
      active = false;
      window.removeEventListener('auth:unauthorized', handleUnauthorized);
    };
  }, []);

  const login = async (email, password) => {
    const data = await auth.login(email, password);
    const initialUser = data.user || { authenticated: true };
    setUser(initialUser);
    await refreshUser(initialUser);
    return data;
  };

  const register = async (email, password, displayName) => {
    const data = await auth.register(email, password, displayName);
    const initialUser = data.user || { authenticated: true };
    setUser(initialUser);
    await refreshUser(initialUser);
    return data;
  };

  const logout = () => {
    auth.logout();
    setUser(null);
  };

  const value = {
    user,
    isAuthenticated: !!user,
    loading,
    login,
    register,
    logout,
    refreshUser,
  };

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth() {
  const context = useContext(AuthContext);
  if (context === undefined) {
    throw new Error('useAuth must be used within an AuthProvider');
  }
  return context;
}
