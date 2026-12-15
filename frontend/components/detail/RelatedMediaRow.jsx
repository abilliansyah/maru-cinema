'use client';

import Link from 'next/link';
import { FilmStrip, CaretRight } from '@phosphor-icons/react';
import FilmCard from '@/components/FilmCard';
import SeriesCard from '@/components/SeriesCard';

export default function RelatedMediaRow({
  mediaType = 'film',
  items = [],
  loading = false,
  collection = null,
}) {
  const list = Array.isArray(items) ? items : [];
  if (!loading && list.length === 0) return null;

  const isSeries = mediaType === 'series';
  const heading = isSeries ? 'Serial Serupa' : 'Film Serupa';

  return (
    <section
      aria-labelledby="related-media-heading"
      className="max-w-[1200px] mx-auto px-4 sm:px-6 lg:px-8 py-12"
    >
      <div className="flex flex-wrap items-center justify-between gap-3 mb-6">
        <div className="flex items-center gap-2.5">
          <span
            className="w-1 h-5 bg-[#e11d48] rounded-sm shrink-0"
            aria-hidden="true"
          />
          <h2
            id="related-media-heading"
            className="text-lg sm:text-xl font-bold text-white tracking-tight"
          >
            {heading}
          </h2>
        </div>

        {collection?.name && (
          collection?.id ? (
            <Link
              href={`/explore?kind=collection&id=${encodeURIComponent(collection.id)}&name=${encodeURIComponent(collection.name)}`}
              className="group inline-flex items-center gap-1.5 bg-[#14181c] border border-white/[0.08] hover:border-[#e11d48]/50 text-xs text-zinc-300 hover:text-white px-2.5 py-1 rounded-md transition-colors"
            >
              <FilmStrip
                weight="bold"
                className="w-3.5 h-3.5 text-[#e11d48] shrink-0"
                aria-hidden="true"
              />
              <span>
                Bagian dari koleksi:{' '}
                <span className="font-semibold text-white">{collection.name}</span>
              </span>
              <CaretRight
                weight="bold"
                className="w-3 h-3 text-zinc-400 group-hover:text-white transition-colors shrink-0"
                aria-hidden="true"
              />
            </Link>
          ) : (
            <div className="inline-flex items-center gap-1.5 bg-[#14181c] border border-white/[0.08] text-xs text-zinc-300 px-2.5 py-1 rounded-md">
              <FilmStrip
                weight="bold"
                className="w-3.5 h-3.5 text-[#e11d48] shrink-0"
                aria-hidden="true"
              />
              <span>
                Bagian dari koleksi:{' '}
                <span className="font-semibold text-white">{collection.name}</span>
              </span>
            </div>
          )
        )}
      </div>

      {loading ? (
        <div
          className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6 gap-4"
          aria-busy="true"
          aria-label={`Memuat ${heading.toLowerCase()}`}
        >
          {Array.from({ length: 6 }).map((_, index) => (
            <div
              key={index}
              className="aspect-[2/3] rounded-md bg-[#14181c] border border-white/[0.08] animate-pulse"
              aria-hidden="true"
            />
          ))}
        </div>
      ) : (
        <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6 gap-4">
          {list.map((entry, index) => {
            if (!entry) return null;
            const key = entry.slug ?? entry.id ?? index;
            return isSeries ? (
              <SeriesCard key={key} item={entry} />
            ) : (
              <FilmCard key={key} film={entry} />
            );
          })}
        </div>
      )}
    </section>
  );
}
