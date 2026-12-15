import { NextResponse } from 'next/server';
import { getPersonExploreData, getCollectionExploreData } from '@/lib/tmdb';

const MAX_CACHE_ENTRIES = 300;
const cache = new Map();

function setCache(key, value) {
  if (!cache.has(key) && cache.size >= MAX_CACHE_ENTRIES) {
    const oldestKey = cache.keys().next().value;
    if (oldestKey !== undefined) {
      cache.delete(oldestKey);
    }
  }
  cache.set(key, value);
}

function parsePositiveInt(value) {
  if (value == null) return null;
  const str = String(value).trim();
  if (!str) return null;
  const num = Number(str);
  return Number.isInteger(num) && num > 0 ? num : null;
}

function buildFallback(kind, name) {
  return {
    kind,
    title: name || '',
    subtitle: kind === 'collection' ? 'Koleksi Franchise' : '',
    biography: '',
    imageUrl: null,
    backdropUrl: null,
    items: [],
  };
}

export async function GET(request) {
  const { searchParams } = new URL(request.url);
  const kind = searchParams.get('kind');
  const idParam = searchParams.get('id');
  const name = (searchParams.get('name') || '').trim();
  const rawRole = searchParams.get('role');
  const role = rawRole === 'cast' || rawRole === 'crew' || rawRole === 'all' ? rawRole : 'all';

  const parsedId = parsePositiveInt(idParam);

  if (kind === 'person') {
    if (!parsedId && !name) {
      return NextResponse.json({ error: 'Person id or name is required' }, { status: 400 });
    }
  } else if (kind === 'collection') {
    if (!parsedId) {
      return NextResponse.json({ error: 'Collection id is required' }, { status: 400 });
    }
  } else {
    return NextResponse.json({ error: 'Invalid kind' }, { status: 400 });
  }

  const cacheKey =
    kind === 'collection'
      ? `collection:${parsedId}`
      : parsedId
        ? `person:id:${parsedId}:${role}`
        : `person:name:${name.toLowerCase()}:${role}`;

  if (cache.has(cacheKey)) {
    return NextResponse.json(cache.get(cacheKey));
  }

  try {
    const data =
      kind === 'collection'
        ? await getCollectionExploreData(parsedId)
        : await getPersonExploreData(parsedId, name, role);

    if (!data) {
      return NextResponse.json(buildFallback(kind, name));
    }

    setCache(cacheKey, data);
    return NextResponse.json(data);
  } catch (err) {
    console.error('TMDB Explore API Error:', err);
    return NextResponse.json(buildFallback(kind, name));
  }
}
