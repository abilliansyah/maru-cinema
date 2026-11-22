'use client';

import { useState, useEffect } from 'react';
import { catalog } from '@/lib/api';

/**
 * Hook untuk fetch daftar film
 */
export function useFilms(options = {}) {
  const [films, setFilms] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  useEffect(() => {
    let mounted = true;

    async function fetchFilms() {
      try {
        setLoading(true);
        setError(null);
        const data = await catalog.list(options);
        
        if (mounted) {
          setFilms(data || []);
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

    fetchFilms();

    return () => {
      mounted = false;
    };
  }, [options.limit, options.offset, options.genre]);

  return { films, loading, error };
}

/**
 * Hook untuk fetch single film by slug
 */
export function useFilm(slug) {
  const [film, setFilm] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  useEffect(() => {
    if (!slug) {
      setLoading(false);
      return;
    }

    let mounted = true;

    async function fetchFilm() {
      try {
        setLoading(true);
        setError(null);
        const data = await catalog.getBySlug(slug);
        
        if (mounted) {
          setFilm(data);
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

    fetchFilm();

    return () => {
      mounted = false;
    };
  }, [slug]);

  return { film, loading, error };
}

/**
 * Hook untuk search films
 */
export function useFilmSearch(query) {
  const [films, setFilms] = useState([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState(null);

  useEffect(() => {
    if (!query || query.trim().length < 2) {
      setFilms([]);
      setLoading(false);
      return;
    }

    let mounted = true;
    const timeoutId = setTimeout(async () => {
      try {
        setLoading(true);
        setError(null);
        const data = await catalog.search(query);
        
        if (mounted) {
          setFilms(data || []);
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
    }, 180); // Debounce 180ms for fast predictive autocomplete

    return () => {
      mounted = false;
      clearTimeout(timeoutId);
    };
  }, [query]);

  return { films, loading, error };
}