/******************************************************************************
Welcome to GDB Online.
GDB online is an online compiler and debugger tool for C, C++, Python, Java, PHP, Ruby, Perl,
C#, OCaml, VB, Swift, Pascal, Fortran, Haskell, Objective-C, Assembly, HTML, CSS, JS, SQLite, Prolog.
Code, Compile, Run and Debug online from anywhere in world.

*******************************************************************************/
package main

import "fmt"

func main() {
    var nama string
    var pilihan, jumlah int
    var harga, subtotal, totalHarga int
    var diskon, totalBayar int
    var promo int
    var ulang string

    fmt.Println("================================")
    fmt.Println("   RESTAURANT ORDER SYSTEM")
    fmt.Println("================================")

    fmt.Print("Masukkan nama pelanggan: ")
    fmt.Scan(&nama)

    totalHarga = 0

    for {
        fmt.Println("\n========== MENU ==========")
        fmt.Println("1. Nasi Goreng  - Rp20.000")
        fmt.Println("2. Mie Goreng   - Rp18.000")
        fmt.Println("3. Ayam Geprek  - Rp22.000")
        fmt.Println("4. Es Teh       - Rp5.000")
        fmt.Println("5. Jus Jeruk    - Rp10.000")
        fmt.Println("6. Kopi Susu    - Rp15.000")

        fmt.Print("Pilih menu (1-6): ")
        fmt.Scan(&pilihan)

        if pilihan < 1 || pilihan > 6 {
            fmt.Println("Menu tidak tersedia!")
            continue
        }

        fmt.Print("Masukkan jumlah pesanan: ")
        fmt.Scan(&jumlah)

        if jumlah <= 0 {
            fmt.Println("Jumlah pesanan tidak valid!")
            continue
        }

        switch pilihan {
        case 1:
            harga = 20000
        case 2:
            harga = 18000
        case 3:
            harga = 22000
        case 4:
            harga = 5000
        case 5:
            harga = 10000
        case 6:
            harga = 15000
        }

        subtotal = harga * jumlah
        totalHarga += subtotal

        fmt.Println("Subtotal: Rp", subtotal)
        fmt.Print("Apakah ingin memesan lagi? (Y/N): ")
        fmt.Scan(&ulang)

        if ulang == "N" || ulang == "n" {
            break
        }
    }

    fmt.Println("\n======= PAKET PROMOSI =======")
    fmt.Println("1. Diskon 10% (Minimal Rp50.000)")
    fmt.Println("2. Diskon 15% (Minimal Rp100.000)")
    fmt.Println("3. Paket Hemat Nasi Goreng + Es Teh Rp22.000")
    fmt.Println("4. Tidak menggunakan promo")

    fmt.Print("Pilih promo: ")
    fmt.Scan(&promo)

    diskon = 0

    switch promo {
    case 1:
        if totalHarga >= 50000 {
            diskon = totalHarga * 10 / 100
        } else {
            fmt.Println("Total belanja belum memenuhi syarat promo!")
        }

    case 2:
        if totalHarga >= 100000 {
            diskon = totalHarga * 15 / 100
        } else {
            fmt.Println("Total belanja belum memenuhi syarat promo!")
        }

    case 3:
        fmt.Println("Promo paket hemat dipilih.")
        fmt.Println("Catatan: Paket hemat belum diterapkan pada total.")

    case 4:
        fmt.Println("Tidak menggunakan promo.")

    default:
        fmt.Println("Pilihan promo tidak valid.")
    }

    totalBayar = totalHarga - diskon

    fmt.Println("\n======= STRUK PEMBAYARAN =======")
    fmt.Println("Nama Pelanggan :", nama)
    fmt.Println("Total Harga    : Rp", totalHarga)
    fmt.Println("Diskon         : Rp", diskon)
    fmt.Println("Total Bayar    : Rp", totalBayar)

    fmt.Println("\n======= METODE PEMBAYARAN =======")
    fmt.Println("1. Tunai")
    fmt.Println("2. Transfer Bank")
    fmt.Println("3. E-Wallet")

    var metode int
    fmt.Print("Pilih metode pembayaran: ")
    fmt.Scan(&metode)

    switch metode {
    case 1:
        fmt.Println("Pembayaran menggunakan Tunai.")
    case 2:
        fmt.Println("Pembayaran menggunakan Transfer Bank.")
    case 3:
        fmt.Println("Pembayaran menggunakan E-Wallet.")
    default:
        fmt.Println("Metode pembayaran tidak valid.")
    }

    fmt.Println("\nPesanan berhasil dibuat!")
    fmt.Println("Terima kasih telah memesan.")
}