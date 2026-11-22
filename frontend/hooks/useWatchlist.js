'use client';

import { useState, useEffect } from 'react';
import { watchlist } from '@/lib/api';
import { useAuth } from './useAuth';

/**
 * Hook untuk manage watchlist
 */
export function useWatchlist() {
  const { isAuthenticated } = useAuth();
  const [items, setItems] = useState([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState(null);

  useEffect(() => {
    if (!isAuthenticated) {
      setItems([]);
      return;
    }

    let mounted = true;

    async function fetchWatchlist() {
      try {
        setLoading(true);
        setError(null);
        const data = await watchlist.list();
        
        if (mounted) {
          setItems(data || []);
        }
      } catch (err) {
        if (mounted) {
          setError(err.message);
        }
      } finally {
        if (mounted) {
          setLoading(false);
        }
      }
    }

    fetchWatchlist();

    return () => {
      mounted = false;
    };
  }, [isAuthenticated]);

  const addToWatchlist = async (filmSlug) => {
    try {
      await watchlist.add(filmSlug);
      // Refresh watchlist
      const data = await watchlist.list();
      setItems(data || []);
    } catch (err) {
      setError(err.message);
      throw err;
    }
  };

  const removeFromWatchlist = async (filmSlug) => {
    try {
      await watchlist.remove(filmSlug);
      // Remove from local state
      setItems((currentItems) => currentItems.filter((film) => film.slug !== filmSlug));
    } catch (err) {
      setError(err.message);
      throw err;
    }
  };

  const isInWatchlist = (filmSlug) => {
    return items.some((film) => film.slug === filmSlug);
  };

  return {
    items,
    loading,
    error,
    addToWatchlist,
    removeFromWatchlist,
    isInWatchlist,
  };
}