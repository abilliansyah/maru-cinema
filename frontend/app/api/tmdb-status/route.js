import { NextResponse } from 'next/server';
import { getTMDBKeyStatus } from '@/lib/tmdb';

export async function GET() {
  const status = getTMDBKeyStatus();
  return NextResponse.json({
    service: 'TMDB Auto-Rotation Client',
    timestamp: new Date().toISOString(),
    ...status,
  });
}

