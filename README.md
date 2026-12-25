# demo-kalender-backend

Backend kalender 2027: menyimpan pengingat per tanggal.

| Rute | Hasil |
|---|---|
| `GET /api/reminders` | semua pengingat, urut tanggal lalu jam |
| `POST /api/reminders` | menambah satu pengingat; 201 dengan pengingatnya, atau 400 `{"error":"…"}` |
| `GET /healthz` | tanda bahwa server menyala |

Bentuk pengingat: `{"id":1,"date":"2027-03-03","time":"08:00","title":"Rapat tim","notes":"","color":"#3b82f6"}`.
Tanggal harus di tahun 2027, `time` boleh kosong, judul 1–100 karakter, catatan paling banyak 500 karakter, dan warna salah satu dari enam pilihan form.

- `PORT`: port server (bawaan 8080).
- `DATA_DIR`: folder berkas `reminders.db` (bawaan: folder kerja). Di pratinjau Prosite, folder ini bertahan saat backend diperbarui.
- Uji: `bash ./run_tests.sh`. Butuh compiler C karena driver SQLite memakai CGO.
