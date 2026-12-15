'use client';

import Image from 'next/image';
import Link from 'next/link';
import { User } from '@phosphor-icons/react';

function getInitials(name = '') {
  const parts = String(name).trim().split(/\s+/).filter(Boolean);
  if (parts.length === 0) return '';
  if (parts.length === 1) return parts[0].slice(0, 2).toUpperCase();
  return `${parts[0][0]}${parts[1][0]}`.toUpperCase();
}

export default function CastCarousel({ cast = [], directors = [], mediaType = 'film' }) {
  if (!Array.isArray(cast) || cast.length === 0) return null;

  const directorList = Array.isArray(directors)
    ? directors.map((name) => String(name || '').trim()).filter(Boolean)
    : [];
  const creditLabel = mediaType === 'series' ? 'Kreator' : 'Sutradara';

  return (
    <section
      aria-labelledby="cast-carousel-heading"
      className="max-w-[1200px] mx-auto px-4 sm:px-6 lg:px-8 py-10"
    >
      <div className="flex flex-wrap items-center justify-between gap-3 mb-5">
        <div className="flex items-center gap-2.5">
          <span
            className="w-1 h-5 bg-[#e11d48] rounded-sm shrink-0"
            aria-hidden="true"
          />
          <h2
            id="cast-carousel-heading"
            className="text-lg sm:text-xl font-bold text-white tracking-tight"
          >
            Pemeran Utama
          </h2>
        </div>

        {directorList.length > 0 && (
          <p className="text-xs sm:text-sm text-zinc-400">
            <span className="text-zinc-500">{creditLabel}: </span>
            <span className="font-medium">
              {directorList.map((name, idx) => (
                <span key={`${name}-${idx}`}>
                  {idx > 0 && ', '}
                  <Link
                    href={`/explore?kind=person&name=${encodeURIComponent(name)}&role=crew`}
                    className="text-zinc-200 hover:text-white underline decoration-white/20 hover:decoration-[#e11d48] underline-offset-4 transition-colors"
                  >
                    {name}
                  </Link>
                </span>
              ))}
            </span>
          </p>
        )}
      </div>

      <div className="flex gap-3 overflow-x-auto scrollbar-hide pb-2">
        {cast.map((person, index) => {
          if (!person) return null;
          const name = person.name || 'Tanpa Nama';
          const character = person.character || '';
          const initials = getInitials(person.name);
          const key = person.id ?? `${name}-${index}`;

          const href = `/explore?kind=person&${person.id ? `id=${encodeURIComponent(person.id)}&` : ''}name=${encodeURIComponent(name)}&role=cast`;

          return (
            <Link
              key={key}
              href={href}
              className="group w-[128px] sm:w-[140px] shrink-0 rounded-md overflow-hidden bg-[#14181c] border border-white/[0.08] hover:border-[#e11d48]/50 transition-colors block"
            >
              <div className="relative aspect-[2/3] w-full bg-zinc-900">
                {person.profileUrl ? (
                  <Image
                    src={person.profileUrl}
                    alt={name}
                    fill
                    sizes="140px"
                    className="object-cover object-top"
                  />
                ) : (
                  <div
                    className="w-full h-full flex flex-col items-center justify-center gap-1.5 text-zinc-500 bg-zinc-900"
                    aria-hidden="true"
                  >
                    <User weight="duotone" className="w-8 h-8 text-zinc-600" />
                    {initials && (
                      <span className="text-xs font-semibold tracking-wider text-zinc-400">
                        {initials}
                      </span>
                    )}
                  </div>
                )}
              </div>

              <div className="p-2.5">
                <p
                  className="text-xs font-semibold text-white group-hover:text-rose-400 transition-colors line-clamp-1"
                  title={name}
                >
                  {name}
                </p>
                {character && (
                  <p
                    className="text-[11px] text-zinc-400 line-clamp-1 mt-0.5"
                    title={character}
                  >
                    {character}
                  </p>
                )}
              </div>
            </Link>
          );
        })}
      </div>
    </section>
  );
}
