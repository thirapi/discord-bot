# Lain Discord Bot

Bot Discord untuk Lain, dibuat seringan mungkin: satu binary Go, satu
dependensi ([discordgo](https://github.com/bwmarrin/discordgo)), tanpa
database dan tanpa web server. Bot menyambung ke Discord lewat gateway,
jadi tidak butuh alamat publik dan bisa jalan di balik NAT, misalnya di
mesin Muse atau VPS terkecil sekalipun.

Untuk sekarang bot bisa:

- `!ping` atau `/ping` — cek online dan lama berjalan
- `!help` atau `/help` — daftar perintah
- dibalas saat di-mention

## Cara menjalankan

### 1. Buat aplikasi bot di Discord

1. Buka [Discord Developer Portal](https://discord.com/developers/applications),
   klik **New Application**, beri nama (misalnya `Lain`).
2. Masuk ke menu **Bot**, klik **Add Bot**, lalu **Reset Token** dan salin
   tokennya. Token ini seperti kata sandi bot: jangan pernah dibagikan,
   jangan di-commit ke GitHub, dan jangan dikirim lewat chat.
3. Di halaman **Bot** yang sama, aktifkan **Message Content Intent**
   pada bagian *Privileged Gateway Intents*. Tanpa ini bot tidak bisa
   membaca isi pesan, jadi perintah `!ping` tidak akan terbaca.
4. Masuk ke menu **OAuth2 > URL Generator**, centang scope `bot` dan
   `applications.commands`, lalu centang permission *View Channels*,
   *Send Messages*, dan *Read Message History*.
5. Buka URL yang dihasilkan, pilih servermu, dan undang botnya.
   Kamu harus punya izin *Manage Server* di server itu.

### 2. Jalankan botnya

```bash
cp .env.example .env   # lalu isi DISCORD_TOKEN di dalamnya
export $(grep -v '^#' .env | xargs)
go run .
```

Atau build jadi satu binary lalu jalankan binary-nya:

```bash
go build -trimpath -ldflags="-s -w" -o discord-bot .
DISCORD_TOKEN=tokenmu ./discord-bot
```

### Konfigurasi

| Variabel           | Wajib | Keterangan                                                                 |
| ------------------ | ----- | -------------------------------------------------------------------------- |
| `DISCORD_TOKEN`    | ya    | Token bot dari Developer Portal.                                           |
| `DISCORD_GUILD_ID` | tidak | ID server untuk mendaftarkan slash command khusus server itu (langsung muncul). Kosongkan untuk command global. |
| `COMMAND_PREFIX`   | tidak | Awalan perintah teks, bawaan `!`.                                          |

## Jalan terus sebagai layanan (systemd)

Contoh unit untuk Linux, sesuaikan path dan user-nya:

```ini
[Unit]
Description=Lain Discord Bot
After=network-online.target

[Service]
ExecStart=/path/ke/discord-bot
EnvironmentFile=/path/ke/.env
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
```

Simpan sebagai `/etc/systemd/system/discord-bot.service`, lalu:

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now discord-bot
```

## Rencana berikutnya

- Terhubung ke Muse supaya mention bisa dijawab sungguhan, bukan sapaan saja.
- Notifikasi satu arah ke channel tertentu (briefing, pengingat tenggat).
- Perintah khusus komunitas sesuai kebutuhan server.
