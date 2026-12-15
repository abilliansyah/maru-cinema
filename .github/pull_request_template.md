## Ringkasan Perubahan
<!-- Jelaskan secara singkat apa yang diubah dan kenapa perubahan ini diperlukan. -->

## Jenis Perubahan
- [ ] `feat`: Fitur baru
- [ ] `fix`: Perbaikan bug
- [ ] `docs`: Dokumentasi / konfigurasi
- [ ] `refactor` / `chore`: Refactor atau pemeliharaan

## Checklist Verifikasi
- [ ] Backend lulus `go test -race -count=1 ./...` dan `go build ./cmd/api` (jika menyentuh kode Go)
- [ ] Frontend lulus `npm test`, `npm run lint`, dan `npm run build` (jika menyentuh `frontend/`)
- [ ] Jika ada perubahan skema DB: migrasi baru memakai nomor urut berikutnya dengan pasangan `.up.sql` dan `.down.sql`
- [ ] Tidak ada file `.env`, `.env.local`, API key, atau cookie sesi asli yang ikut ter-commit
- [ ] Copy UI baru menggunakan Bahasa Indonesia dan mengikuti desain MARU (`AGENTS.md`)
