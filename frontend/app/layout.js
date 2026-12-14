import { Inter, Cinzel } from 'next/font/google'
import './globals.css'
import { AuthProvider } from '@/hooks/useAuth'
import { ToastProvider } from '@/hooks/useToast'

const inter = Inter({ 
  subsets: ['latin'],
  weight: ['300', '400', '500', '600', '700'],
  display: 'swap',
  variable: '--font-inter',
})

const cinzel = Cinzel({
  subsets: ['latin'],
  weight: ['600', '700', '800', '900'],
  display: 'block',
  variable: '--font-cinematic',
})

export const metadata = {
  title: 'MARU - Streaming Film & Serial TV Bioskop',
  description: 'Nonton film dan serial TV streaming cinema terbaik subtitle Indonesia gratis di MARU.',
}

export default function RootLayout({ children }) {
  return (
    <html lang="id" className="scroll-smooth">
      <body className={`${inter.className} ${cinzel.variable} bg-[#07080b] text-slate-100 antialiased selection:bg-rose-600 selection:text-white`}>
        <AuthProvider>
          <ToastProvider>
            {children}
          </ToastProvider>
        </AuthProvider>
      </body>
    </html>
  )
}
