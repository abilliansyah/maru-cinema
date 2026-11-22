import Link from 'next/link';
import {
  InstagramLogo,
  TwitterLogo,
  GithubLogo,
  EnvelopeSimple,
} from '@phosphor-icons/react/dist/ssr';

const NAV_COL = [
  {
    heading: 'Jelajahi',
    links: [
      { href: '/films',     label: 'Semua Film'    },
      { href: '/series',    label: 'Serial TV'     },
      { href: '/search',    label: 'Pencarian'     },
      { href: '/watchlist', label: 'Daftar Tonton' },
    ],
  },
  {
    heading: 'Akun',
    links: [
      { href: '/login',    label: 'Masuk'       },
      { href: '/register', label: 'Daftar Baru' },
      { href: '/watchlist', label: 'Watchlist'  },
    ],
  },
];

const SOCIAL = [
  { href: 'https://instagram.com', Icon: InstagramLogo, label: 'Instagram' },
  { href: 'https://twitter.com',   Icon: TwitterLogo,   label: 'Twitter'   },
  { href: 'https://github.com',    Icon: GithubLogo,    label: 'GitHub'    },
];

export default function Footer() {
  const year = new Date().getFullYear();

  return (
    <footer className="bg-[#07080b] border-t border-white/[0.06] mt-12">
      <div className="max-w-[1440px] mx-auto px-6 sm:px-10 py-12">
        <div className="flex flex-col md:flex-row gap-8 md:gap-16">

          {/* Brand */}
          <div className="flex-shrink-0">
            <Link href="/" className="group select-none">
              <span className="font-cinematic text-2xl font-black tracking-[0.12em] text-transparent bg-clip-text bg-gradient-to-r from-rose-500 to-amber-400 group-hover:from-rose-400 group-hover:to-amber-300 transition-all duration-300">
                MARU
              </span>
            </Link>
            <p className="mt-3 text-slate-400 text-sm leading-relaxed max-w-xs">
              Platform streaming cinema generasi baru. Ribuan koleksi film dan serial TV terbaik dengan kualitas audio visual sinematik.
            </p>
            {/* Social icons */}
            <div className="flex items-center gap-2 mt-4">
              {SOCIAL.map(({ href, Icon, label }) => (
                <a
                  key={href}
                  href={href}
                  target="_blank"
                  rel="noopener noreferrer"
                  aria-label={label}
                  className="p-2 rounded bg-white/[0.05] text-slate-500 hover:text-white hover:bg-white/[0.1] transition-all duration-200"
                >
                  <Icon weight="fill" className="w-4 h-4" aria-hidden="true" />
                </a>
              ))}
            </div>
          </div>

          {/* Nav columns */}
          <div className="flex gap-12 flex-wrap">
            {NAV_COL.map(({ heading, links }) => (
              <div key={heading}>
                <h3 className="text-white text-xs font-semibold uppercase tracking-widest mb-4">
                  {heading}
                </h3>
                <ul className="space-y-2.5">
                  {links.map(({ href, label }) => (
                    <li key={href}>
                      <Link
                        href={href}
                        className="text-slate-500 hover:text-white text-sm transition-colors duration-150"
                      >
                        {label}
                      </Link>
                    </li>
                  ))}
                </ul>
              </div>
            ))}
          </div>

          {/* Contact */}
          <div className="md:ml-auto">
            <h3 className="text-white text-xs font-semibold uppercase tracking-widest mb-4">
              Kontak
            </h3>
            <a
              href="mailto:support@marucinema.com"
              className="inline-flex items-center gap-2 text-slate-500 hover:text-white text-sm transition-colors duration-150"
            >
              <EnvelopeSimple weight="bold" className="w-4 h-4" aria-hidden="true" />
              support@marucinema.com
            </a>
          </div>
        </div>

        {/* Bottom bar */}
        <div className="mt-8 pt-6 border-t border-white/[0.04] flex flex-col sm:flex-row justify-between items-center gap-2">
          <p className="text-slate-500 text-xs">
            © {year} MARU Cinema. Hak cipta dilindungi undang-undang.
          </p>
          <p className="text-slate-600 text-xs">
            Dibuat dengan Next.js &amp; Tailwind CSS
          </p>
        </div>
      </div>
    </footer>
  );
}
