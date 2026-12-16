'use client';

import { useState } from 'react';
import Link from 'next/link';
import Image from 'next/image';
import {
  ArrowRight,
  CheckCircle,
  DownloadSimple,
  FilmSlate,
  MagnifyingGlass,
  SpinnerGap,
  Warning,
} from '@phosphor-icons/react';
import { admin } from '@/lib/api';

function getDetailHref(mediaType, slug) {
  return mediaType === 'series' ? `/series/${slug}` : `/film/${slug}`;
}

function getItemKey(item) {
  return `${item.media_type}:${item.slug}`;
}

export default function IDLIXImportPanel({ adminKey, onImported }) {
  const [query, setQuery] = useState('');
  const [searching, setSearching] = useState(false);
  const [results, setResults] = useState([]);
  const [hasSearched, setHasSearched] = useState(false);

  const [importingKeys, setImportingKeys] = useState({});
  const [importedKeys, setImportedKeys] = useState({});

  const [error, setError] = useState(null);
  const [directImportSuccess, setDirectImportSuccess] = useState(null);

  const trimmedQuery = query.trim();
  const isDirectUrl = /^https?:\/\//i.test(trimmedQuery);

  const handleSubmit = async (e) => {
    e.preventDefault();
    if (!trimmedQuery) return;

    setError(null);
    setDirectImportSuccess(null);

    if (isDirectUrl) {
      try {
        setSearching(true);
        const res = await admin.importIDLIX(adminKey, { url: trimmedQuery });
        const item = res?.item || res;
        const mediaType = item?.media_type === 'series' ? 'series' : 'film';
        const slug = item?.slug || '';
        const title = item?.title || slug || 'Item';

        setDirectImportSuccess({
          title,
          mediaType,
          slug,
          href: slug ? getDetailHref(mediaType, slug) : null,
        });
        setQuery('');
        onImported?.();
      } catch (err) {
        setError(err.message || 'Gagal mengimpor dari URL Internet Archive.');
      } finally {
        setSearching(false);
      }
      return;
    }

    try {
      setSearching(true);
      const data = await admin.searchIDLIX(adminKey, trimmedQuery);
      setResults(Array.isArray(data) ? data : []);
      setHasSearched(true);
    } catch (err) {
      setError(err.message || 'Gagal mencari di Internet Archive.');
      setResults([]);
    } finally {
      setSearching(false);
    }
  };

  const handleImportItem = async (item) => {
    const key = getItemKey(item);
    setError(null);
    setImportingKeys((prev) => ({ ...prev, [key]: true }));

    try {
      await admin.importIDLIX(adminKey, {
        media_type: item.media_type,
        slug: item.slug,
      });
      setImportedKeys((prev) => ({ ...prev, [key]: true }));
      onImported?.();
    } catch (err) {
      setError(err.message || `Gagal mengimpor "${item.title}".`);
    } finally {
      setImportingKeys((prev) => {
        const next = { ...prev };
        delete next[key];
        return next;
      });
    }
  };

  return (
    <section className="bg-[#0c0d12] border border-white/[0.08] rounded-xl p-5 space-y-5">
      {/* Header */}
      <div>
        <h2 className="text-base font-semibold text-white flex items-center gap-2">
          <MagnifyingGlass weight="duotone" className="w-5 h-5 text-rose-500" />
          Cari &amp; Impor dari Internet Archive
        </h2>
        <p className="text-xs text-slate-400 mt-1">
          Cari film public-domain yang belum ada di MARU, atau tempel URL archive.org/details/... langsung.
        </p>
      </div>

      {/* Search / Direct URL Form */}
      <form onSubmit={handleSubmit} className="flex flex-col sm:flex-row gap-3">
        <div className="relative flex-1">
          <div className="absolute inset-y-0 left-0 pl-3.5 flex items-center pointer-events-none">
            <MagnifyingGlass weight="bold" className="w-4 h-4 text-slate-500" />
          </div>
          <input
            type="text"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="Ketik judul film atau tempel URL archive.org/details/..."
            className="w-full bg-zinc-900 border border-white/[0.1] rounded-lg pl-10 pr-4 py-2.5 text-white text-sm focus:border-rose-500 focus:outline-none placeholder-slate-500 transition-colors"
          />
        </div>
        <button
          type="submit"
          disabled={searching || !trimmedQuery}
          className="inline-flex items-center justify-center gap-2 px-5 py-2.5 rounded-lg bg-[#e11d48] hover:bg-rose-500 text-white text-sm font-semibold transition-colors disabled:opacity-50 disabled:cursor-not-allowed shrink-0"
        >
          {searching ? (
            <SpinnerGap weight="bold" className="w-4 h-4 animate-spin" />
          ) : isDirectUrl ? (
            <DownloadSimple weight="bold" className="w-4 h-4" />
          ) : (
            <MagnifyingGlass weight="bold" className="w-4 h-4" />
          )}
          {searching
            ? isDirectUrl
              ? 'Mengimpor...'
              : 'Mencari...'
            : isDirectUrl
            ? 'Impor URL'
            : 'Cari di Archive'}
        </button>
      </form>

      {/* Error Banner */}
      {error && (
        <div className="rounded-lg p-3.5 text-xs flex items-start gap-2.5 border bg-red-950/40 border-red-800/50 text-red-300">
          <Warning weight="bold" className="w-4 h-4 mt-0.5 shrink-0" />
          <span>{error}</span>
        </div>
      )}

      {/* Direct URL Import Success Banner */}
      {directImportSuccess && (
        <div className="rounded-lg p-3.5 text-xs flex flex-wrap items-center justify-between gap-3 border bg-emerald-950/40 border-emerald-800/50 text-emerald-300">
          <div className="flex items-center gap-2">
            <CheckCircle weight="bold" className="w-4 h-4 shrink-0" />
            <span>
              Berhasil mengimpor <strong className="text-white">{directImportSuccess.title}</strong> ke MARU.
            </span>
          </div>
          {directImportSuccess.href && (
            <Link
              href={directImportSuccess.href}
              className="inline-flex items-center gap-1 px-3 py-1 rounded-md bg-emerald-900/60 hover:bg-emerald-800/70 border border-emerald-700/50 text-emerald-200 font-semibold transition-colors"
            >
              Buka <ArrowRight weight="bold" className="w-3.5 h-3.5" />
            </Link>
          )}
        </div>
      )}

      {/* Search Results Grid */}
      {hasSearched && !searching && results.length === 0 && (
        <div className="rounded-lg bg-zinc-900/60 border border-white/[0.06] p-8 text-center text-sm text-slate-400">
          Tidak ditemukan hasil di IDLIX untuk kata kunci tersebut.
        </div>
      )}

      {results.length > 0 && (
        <div className="space-y-3">
          <div className="text-xs text-slate-400">
            Menampilkan <span className="text-white font-semibold">{results.length}</span> hasil dari IDLIX
          </div>
          <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            {results.map((item) => {
              const key = getItemKey(item);
              const isSeries = item.media_type === 'series';
              const isImporting = Boolean(importingKeys[key]);
              const isJustImported = Boolean(importedKeys[key]);
              const isInDb = Boolean(item.already_in_db) || isJustImported;
              const detailHref = getDetailHref(item.media_type, item.slug);

              return (
                <article
                  key={key}
                  className="bg-zinc-900/60 border border-white/[0.08] rounded-xl p-3.5 flex gap-3.5 hover:border-white/[0.15] transition-colors"
                >
                  {/* 2:3 Poster Thumbnail */}
                  <div className="relative w-20 shrink-0 aspect-[2/3] rounded-lg overflow-hidden bg-zinc-950 border border-white/[0.06]">
                    {item.poster_url ? (
                      <Image
                        src={item.poster_url}
                        alt={item.title}
                        fill
                        unoptimized
                        className="object-cover"
                        sizes="80px"
                      />
                    ) : (
                      <div className="w-full h-full flex items-center justify-center text-slate-600">
                        <FilmSlate weight="duotone" className="w-7 h-7" />
                      </div>
                    )}
                  </div>

                  {/* Content */}
                  <div className="flex-1 min-w-0 flex flex-col justify-between gap-2">
                    <div className="space-y-1">
                      <div className="flex flex-wrap items-center gap-1.5">
                        <span
                          className={`px-2 py-0.5 rounded text-[10px] font-bold uppercase tracking-wider border ${
                            isSeries
                              ? 'bg-sky-950/60 border-sky-700/40 text-sky-300'
                              : 'bg-rose-950/60 border-rose-700/40 text-rose-300'
                          }`}
                        >
                          {isSeries ? 'SERIAL TV' : 'FILM'}
                        </span>
                        {item.release_year > 0 && (
                          <span className="text-xs text-slate-400 font-mono">
                            {item.release_year}
                          </span>
                        )}
                      </div>

                      <h3 className="text-sm font-semibold text-white leading-snug truncate" title={item.title}>
                        {item.title}
                      </h3>

                      {item.overview && (
                        <p className="text-xs text-slate-400 line-clamp-2 leading-relaxed">
                          {item.overview}
                        </p>
                      )}
                    </div>

                    {/* Action Row */}
                    <div className="flex flex-wrap items-center gap-2 pt-1">
                      {isInDb ? (
                        <>
                          <span className="inline-flex items-center gap-1 px-2.5 py-1 rounded-md bg-emerald-950/60 border border-emerald-700/50 text-emerald-400 text-xs font-semibold">
                            {isJustImported ? '✓ Berhasil Diimpor' : 'Sudah Ada di MARU'}
                          </span>
                          <Link
                            href={detailHref}
                            className="inline-flex items-center gap-1 px-2.5 py-1 rounded-md bg-zinc-800 hover:bg-zinc-700 border border-white/[0.08] text-white text-xs font-medium transition-colors"
                          >
                            Buka →
                          </Link>
                        </>
                      ) : (
                        <button
                          type="button"
                          onClick={() => handleImportItem(item)}
                          disabled={isImporting}
                          className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-md bg-[#e11d48] hover:bg-rose-500 text-white text-xs font-semibold transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
                        >
                          {isImporting ? (
                            <>
                              <SpinnerGap weight="bold" className="w-3.5 h-3.5 animate-spin" />
                              Mengimpor...
                            </>
                          ) : (
                            '+ Impor ke MARU'
                          )}
                        </button>
                      )}
                    </div>
                  </div>
                </article>
              );
            })}
          </div>
        </div>
      )}
    </section>
  );
}
