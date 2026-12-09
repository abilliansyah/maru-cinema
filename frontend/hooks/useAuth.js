'use client';

import { useState, useEffect, useCallback, createContext, useContext } from 'react';
import { auth } from '@/lib/api';

const AuthContext = createContext({
  user: null,
  isAuthenticated: false,
  emailVerified: false,
  loading: true,
  login: async () => {},
  register: async () => {},
  logout: async () => {},
  refreshUser: async () => null,
});

export function AuthProvider({ children }) {
  const [user, setUser] = useState(null);
  const [loading, setLoading] = useState(true);

  const refreshUser = useCallback(async () => {
    try {
      const profileData = await auth.me();
      const hydrated = profileData?.user || profileData || null;
      setUser(hydrated);
      return hydrated;
    } catch (err) {
      if (err?.status !== 401) {
        console.error('Failed to refresh auth session:', err);
      }
      setUser(null);
      return null;
    }
  }, []);

  useEffect(() => {
    let active = true;

    async function hydrate() {
      try {
        const profileData = await auth.me();
        if (!active) return;
        setUser(profileData?.user || profileData || null);
      } catch (err) {
        if (!active) return;
        if (err?.status !== 401) {
          console.error('Failed to hydrate auth session:', err);
        }
        setUser(null);
      } finally {
        if (active) {
          setLoading(false);
        }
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

  const clearVerifyBannerDismissed = () => {
    if (typeof window === 'undefined') return;
    try {
      sessionStorage.removeItem('maru_verify_banner_dismissed');
    } catch {
      // ignore storage errors
    }
  };

  const login = async (email, password, remember = true) => {
    const data = await auth.login(email, password, remember);
    clearVerifyBannerDismissed();
    await refreshUser();
    return data;
  };

  const register = async (email, password, displayName, remember = true) => {
    const data = await auth.register(email, password, displayName, remember);
    clearVerifyBannerDismissed();
    await refreshUser();
    return data;
  };

  const logout = async () => {
    await auth.logout();
    clearVerifyBannerDismissed();
    setUser(null);
  };

  const value = {
    user,
    isAuthenticated: !!user,
    emailVerified: Boolean(user?.email_verified),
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
