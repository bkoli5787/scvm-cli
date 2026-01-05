# SCVM-CLI (Supply Chain Vulnerability Mapper)

![Go Version](https://img.shields.io/badge/go-%3E%3D1.20-blue)
![Platform](https://img.shields.io/badge/platform-windows%20%7C%20linux%20%7C%20macos-lightgrey)
![License](https://img.shields.io/badge/license-MIT-green)

**SCVM-CLI** adalah tool keamanan *Universal Dependency Scanner* berbasis terminal (CLI) yang dirancang untuk mendeteksi kerentanan (*vulnerabilities*) pada rantai pasok aplikasi.

Tool ini mampu memindai dependensi proyek baik dari **Repository GitHub** maupun **Folder Lokal**, lalu mencocokkannya secara *real-time* dengan database **OSV.dev** (Google's Open Source Vulnerabilities).

## 🚀 Fitur Unggulan

* **Universal Scanning:** Mendukung scan langsung ke URL GitHub (`-url`) atau direktori lokal di komputer (`-path`).
* **Polyglot Support:** Mendeteksi otomatis file manifest dari berbagai ekosistem:
    * 🐘 PHP (`composer.lock`)
    * 🟢 Node.js (`package.json`, `package-lock.json`, `yarn.lock`)
    * 🐹 Go (`go.mod`)
    * 🐍 Python (`requirements.txt`)
    * 🦀 Rust (`Cargo.lock`)
    * ☕ Java (`pom.xml`)
* **Deep Hydration Logic:** Mengambil detail lengkap kerentanan (Summary & Severity) secara akurat, memastikan tidak ada data "UNKNOWN".
* **Remediation Advice:** Memberikan saran perbaikan versi (**Fixed In**) agar pengguna tahu versi aman untuk upgrade.
* **Smart Filtering:** Filter hasil scan berdasarkan tingkat bahaya (`LOW`, `MEDIUM`, `HIGH`, `CRITICAL`).
* **Flexible Reporting:** Ekspor hasil audit ke format **JSON** (untuk mesin) atau **TXT** (laporan rapi untuk manusia).
* **Interactive Mode:** Menu ramah pengguna jika dijalankan tanpa argumen.

## 📦 Instalasi

### Opsi 1: Download Binary (Recommended)
Unduh file `.exe` (Windows) atau binary (Linux/Mac) terbaru dari halaman [Releases](https://github.com/username/scvm-cli/releases).

### Opsi 2: Build dari Source
Pastikan **Go 1.20+** sudah terinstall.

1.  Clone repository:
    ```bash
    git clone [https://github.com/username/scvm-cli.git](https://github.com/username/scvm-cli.git)
    cd scvm-cli
    ```
2.  Build aplikasi:
    ```bash
    # Untuk Windows
    go build -ldflags="-s -w" -o scvm.exe cmd/scvm/main.go

    # Untuk Linux/Mac
    go build -ldflags="-s -w" -o scvm cmd/scvm/main.go
    ```

## 💻 Cara Penggunaan

### 1. Mode Interaktif (Paling Mudah)
Cukup jalankan aplikasi tanpa argumen, dan ikuti petunjuk di layar.
```bash
./scvm