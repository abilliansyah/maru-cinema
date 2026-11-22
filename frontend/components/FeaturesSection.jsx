'use client';

import { Shield, Gauge, Subtitles, DeviceMobile } from '@phosphor-icons/react';

const FEATURES = [
  {
    Icon: Gauge,
    title: 'Streaming 1080p',
    desc: 'Nikmati kualitas full HD tanpa buffering. Stream langsung dari server CDN terpercaya.',
  },
  {
    Icon: Subtitles,
    title: 'Subtitle Indonesia',
    desc: 'Semua konten dilengkapi subtitle Bahasa Indonesia yang dapat diaktifkan kapan saja.',
  },
  {
    Icon: DeviceMobile,
    title: 'Multi-Platform',
    desc: 'Tonton di mana saja — ponsel, tablet, laptop, semua terdukung penuh.',
  },
  {
    Icon: Shield,
    title: 'Tanpa Iklan',
    desc: 'Pengalaman menonton yang bersih tanpa gangguan iklan atau pop-up.',
  },
];

export default function FeaturesSection() {
  return (
    <section className="py-20 bg-zinc-950">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        {/* Header */}
        <div className="text-center mb-14">
          <p className="text-xs font-semibold tracking-widest text-rose-500 uppercase mb-3">Kenapa FilmStream?</p>
          <h2 className="text-3xl sm:text-4xl font-bold text-white tracking-tight">
            Pengalaman streaming
            <span className="text-transparent bg-clip-text bg-gradient-to-r from-rose-400 to-orange-300"> terbaik</span>
          </h2>
        </div>

        {/* Feature Grid */}
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-5">
          {FEATURES.map(({ Icon, title, desc }) => (
            <div
              key={title}
              className="group relative p-6 rounded-2xl bg-white/[0.03] border border-white/[0.06] hover:border-rose-500/30 hover:bg-white/[0.05] transition-all duration-300"
            >
              {/* Icon */}
              <div className="w-11 h-11 rounded-xl bg-rose-600/10 flex items-center justify-center mb-5 group-hover:bg-rose-600/20 transition-colors duration-300">
                <Icon weight="duotone" className="w-6 h-6 text-rose-400" aria-hidden="true" />
              </div>

              <h3 className="text-white font-semibold text-sm mb-2">{title}</h3>
              <p className="text-slate-500 text-sm leading-relaxed">{desc}</p>
            </div>
          ))}
        </div>
      </div>
    </section>
  );
}
