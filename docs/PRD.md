# Product Requirements Document (PRD)
## TaskFlow — To-Do List & Calendar Web Application

| | |
|---|---|
| **Versi** | 1.0 |
| **Tanggal** | 28 Juni 2026 |
| **Status** | Draft → Ready for Development |
| **Author** | Engineering (squad2) |
| **Sumber** | AI Engineer Take-Home Assignment (aidece.ai) |

---

## 1. Ringkasan Produk (Overview)

**TaskFlow** adalah aplikasi web manajemen tugas (to-do list) yang terintegrasi dengan
tampilan kalender interaktif. Pengguna dapat mengorganisir aktivitas harian mereka,
melihat dan membuat tugas berdasarkan tanggal, serta melacak status penyelesaian tugas.

Setiap pengguna memiliki akun pribadi yang terautentikasi, dan hanya dapat mengakses
serta mengelola data tugas miliknya sendiri (data isolation per-user).

### 1.1 Tujuan (Goals)

1. Menyediakan pengalaman manajemen tugas yang cepat, intuitif, dan modern.
2. Menampilkan tugas dalam dua format: **List view** dan **Board view** (Kanban), serta
   **Calendar view** untuk navigasi berbasis tanggal.
3. Memastikan keamanan: autentikasi yang kuat, otorisasi per-user, dan persistensi data
   yang andal di database.
4. Dibangun dengan standar industri & siap produksi (containerized, tested, documented, CI/CD).

### 1.2 Non-Goals (di luar cakupan v1)

- Kolaborasi multi-user / shared workspace.
- Notifikasi push / mobile native app.
- Integrasi pihak ketiga (Google Calendar sync, Slack, dsb).
- Recurring tasks (tugas berulang) — dapat menjadi roadmap berikutnya.

---

## 2. Target Pengguna & Persona

| Persona | Kebutuhan utama |
|---|---|
| **Profesional sibuk** | Cepat menambah tugas, melihat agenda per hari, melacak progress. |
| **Pelajar / mahasiswa** | Mengorganisir deadline tugas dengan kalender visual. |
| **Pengguna umum** | To-do list sederhana dengan UX yang bersih dan dark mode. |

---

## 3. Functional Requirements

Diturunkan langsung dari dokumen assignment, ditandai prioritas:
**[MUST]** = wajib, **[BONUS]** = nilai tambah.

### 3.1 User Authentication **[MUST]**

| ID | Requirement | Detail |
|---|---|---|
| AUTH-1 | User Registration | Daftar dengan email + password. Validasi format & kekuatan password. |
| AUTH-2 | User Login | Login mengembalikan access token (JWT) + refresh token (session di Redis). |
| AUTH-3 | User Logout | Invalidasi session/refresh token di Redis. |
| AUTH-4 | Protected routes | Route API & halaman frontend dilindungi; redirect ke login bila tidak terautentikasi. |
| AUTH-5 | Data isolation | Setiap query tugas difilter berdasarkan `user_id` dari token. Tidak boleh ada akses lintas-user. |
| AUTH-6 | Email verification | **[BONUS]** Verifikasi email saat registrasi (token via email). |

### 3.2 Calendar **[MUST]**

| ID | Requirement |
|---|---|
| CAL-1 | Menampilkan tugas berdasarkan tanggal (badge/indikator jumlah tugas di tanggal). |
| CAL-2 | Memilih tanggal apapun pada kalender. |
| CAL-3 | Menampilkan semua tugas pada tanggal terpilih. |
| CAL-4 | Membuat tugas baru langsung untuk tanggal terpilih (pre-fill date). |

### 3.3 Task Management **[MUST]**

Operasi CRUD penuh:

| ID | Requirement |
|---|---|
| TASK-1 | Create task |
| TASK-2 | Edit task |
| TASK-3 | Delete task (dengan konfirmasi) |
| TASK-4 | View task details |

**Atribut Task:**

| Field | Tipe | Wajib | Keterangan |
|---|---|---|---|
| `title` | string | ✅ | Judul tugas (maks 200 char). |
| `description` | text | ➖ | Deskripsi panjang. |
| `date` | date | ✅ | Tanggal tugas. |
| `status` | enum | ✅ | `not_started` \| `in_progress` \| `done`. Default `not_started`. |
| `priority` | enum | ➖ | **[BONUS]** `low` \| `mid` \| `high`. Sesuai desain referensi. |
| `tags` | string[] | ➖ | **[BONUS]** mis. "Work", "Health". Sesuai desain referensi. |

**Status yang tersedia (sesuai assignment):**
- `Not Started` → `not_started`
- `In Progress` → `in_progress`
- `Done` → `done`

### 3.4 Dashboard **[MUST]**

| ID | Requirement |
|---|---|
| DASH-1 | Calendar view terintegrasi. |
| DASH-2 | Task list untuk tanggal terpilih. |
| DASH-3 | Ringkasan jumlah tugas per status (Not Started / In Progress / Done). |
| DASH-4 | **[BONUS]** Board view (Kanban) dengan kolom To Do / In Progress / Done. |

### 3.5 Database **[MUST]**

- Semua data user & task dipersistensikan di **PostgreSQL**.
- Local storage **tidak** cukup untuk data primer.
- **Redis** digunakan untuk session/refresh token store & caching ringan (bukan sumber kebenaran data).

---

## 4. Bonus Features (Direncanakan)

Dari daftar bonus assignment, yang akan diimplementasikan ditandai ✅:

| Bonus | Status | Catatan |
|---|---|---|
| Task filtering by status | ✅ | Filter di list & board view. |
| Search functionality | ✅ | Search tugas by title/description (sesuai search bar di desain). |
| Responsive UI | ✅ | Mobile → desktop. |
| Modern UI/UX | ✅ | Mengikuti desain referensi (TaskPro/TaskFlow). |
| Drag-and-drop | ✅ | Board view: pindah antar kolom status (dnd-kit). |
| Dark mode | ✅ | Toggle light/dark. |
| Email verification | ⚠️ Opsional | Tergantung waktu; pakai mailhog/log di dev. |
| API documentation | ✅ | OpenAPI/Swagger via swaggo. |
| Unit / integration tests | ✅ | Backend (testify + testcontainers), frontend (Vitest). |
| Docker support | ✅ | docker-compose: api, db, redis, web. |
| CI/CD setup | ✅ | GitHub Actions: lint, test, build. |
| Deployment | ⚠️ Opsional | Railway/Render/Fly.io + Vercel (frontend). |
| Well-structured Git history | ✅ | Conventional Commits, PR-per-fitur. |

---

## 5. Desain & UI/UX

Mengacu pada desain referensi pada lampiran assignment (gaya "TaskPro").

### 5.1 Layout

- **Sidebar kiri** (gelap): Logo, navigasi (Dashboard, Tasks, Goals*, Time*, Calendar),
  Settings, Log Out. *(Goals/Time opsional — fokus Dashboard, Tasks, Calendar)*.
- **Top bar**: Search tasks, profil pengguna (nama + avatar + dropdown).
- **Main content**: judul section, toggle **List / Board**, tombol sort, tombol **+ (add task)**.

### 5.2 Komponen kunci

| Komponen | Deskripsi |
|---|---|
| **Task List View** | Tugas dikelompokkan per status (To Do, In Progress, Done) dengan kolom: Task, Due Date, Task Tags, Priority. Checkbox untuk toggle done. |
| **Task Board View** | Kolom Kanban: To Do (n), In Progress (n), Done (n). Kartu menampilkan judul, progress bar subtasks*, tags, priority, due date. Drag-and-drop antar kolom. |
| **Calendar** | Month view, tanggal dapat dipilih, indikator tugas, klik tanggal → daftar tugas + tombol tambah. |
| **Task Modal** | Form create/edit: title, description, date, status, priority, tags. |
| **Status Summary** | Kartu ringkasan jumlah per status di dashboard. |

### 5.3 Design Tokens

- **Warna aksen**: Biru (`#2563EB` / blue-600) untuk tombol primer & state aktif.
- **Priority chips**: High = merah lembut, Mid = kuning lembut, Low = hijau lembut.
- **Tag chips**: Work = biru lembut, Health = teal/biru muda.
- **Tipografi**: Sans-serif (Inter), heading tebal.
- **Spacing**: kartu rounded-xl, shadow halus, padding lega.
- **Dark mode**: background slate-900, kartu slate-800.

> Sumber kebenaran desain final akan diturunkan ke komponen Tailwind + shadcn/ui agar
> konsisten dengan referensi.

---

## 6. Non-Functional Requirements

| Kategori | Target |
|---|---|
| **Keamanan** | Password di-hash (bcrypt, cost ≥ 12). JWT signed (HS256/RS256). Refresh token rotation. Rate limiting pada auth. CORS ketat. Input validation & sanitization. HTTPS di produksi. |
| **Performa** | Response API p95 < 200ms untuk operasi CRUD. Index DB pada `(user_id, date)`. Caching ringan di Redis. |
| **Reliabilitas** | Graceful shutdown. Health check endpoint. Migrasi DB versioned. |
| **Maintainability** | Clean/layered architecture. Linting (golangci-lint, ESLint). Type-safety (TypeScript, sqlc). |
| **Observability** | Structured logging (slog). Request ID. Error tracking siap (hook Sentry opsional). |
| **Testability** | Unit + integration test, coverage core logic ≥ 60%. |
| **Aksesibilitas** | Kontras memadai, focus state, label form. |

---

## 7. Pemetaan ke Evaluation Criteria

Memastikan setiap kriteria penilaian assignment terpenuhi:

| Kriteria Evaluasi | Bagaimana Dipenuhi |
|---|---|
| Completeness of required features | Semua [MUST] di Bab 3 terimplementasi & teruji. |
| Code quality & project structure | Layered architecture, linting, naming konsisten, modul terpisah. |
| Software architecture | Handler → Service → Repository (backend); feature-based (frontend). Lihat ARCHITECTURE di PLAN.md. |
| Database design | Skema ternormalisasi, FK, index, enum, migrasi versioned. |
| UI/UX quality | Mengikuti desain referensi, responsive, dark mode, modern. |
| Authentication & security | JWT + Redis session, bcrypt, refresh rotation, rate limit, RBAC per-user. |
| Performance & maintainability | Index, caching, sqlc type-safe, struktur modular. |
| Error handling | Error envelope konsisten, HTTP status tepat, validasi, graceful failure. |
| Documentation quality | README komprehensif + Swagger + dokumen ini. |
| Overall engineering best practices | Docker, CI/CD, tests, conventional commits, env config, secrets handling. |

---

## 8. Acceptance Criteria (Definition of Done)

Fitur dianggap selesai bila:

1. ✅ User dapat register, login, logout; route terlindungi; tidak bisa akses tugas user lain.
2. ✅ User dapat CRUD tugas dengan seluruh atribut wajib.
3. ✅ Kalender menampilkan & memfilter tugas per tanggal; bisa buat tugas dari tanggal terpilih.
4. ✅ Dashboard menampilkan kalender, daftar tugas tanggal terpilih, dan ringkasan per status.
5. ✅ List & Board view berfungsi; drag-and-drop mengubah status.
6. ✅ Filter status & search berfungsi.
7. ✅ Data tersimpan di PostgreSQL; session di Redis.
8. ✅ Aplikasi berjalan via `docker compose up`.
9. ✅ Tests hijau di CI; README lengkap; Swagger tersedia.
10. ✅ Responsive + dark mode berfungsi.

---

## 9. Risiko & Mitigasi

| Risiko | Mitigasi |
|---|---|
| Waktu terbatas (deadline 30 Juni 2026) | Prioritaskan [MUST] dulu, bonus inkremental. Lihat fase di PLAN.md. |
| Kompleksitas JWT + Redis rotation | Gunakan pola standar (access pendek + refresh di Redis). |
| Konsistensi desain | Pakai design tokens + komponen reusable sejak awal. |
| Timezone pada `date` | Simpan `date` sebagai DATE (tanpa time) UTC-agnostic; tangani di layer aplikasi. |

---

*Detail arsitektur, keputusan teknis, dan rencana eksekusi bertahap ada di
[PLAN.md](./PLAN.md).*
