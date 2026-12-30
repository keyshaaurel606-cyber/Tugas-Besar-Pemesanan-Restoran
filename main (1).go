/******************************************************************************

Welcome to GDB Online.
  GDB online is an online compiler and debugger tool for C, C++, Python, PHP, Ruby, 
  C#, OCaml, VB, Perl, Swift, Prolog, Javascript, Pascal, COBOL, HTML, CSS, JS
  Code, Compile, Run and Debug online from anywhere in world.

*******************************************************************************/
package main

import "fmt"

func main() {
    var nama, ulang string
    var pilihan, jumlah, harga, total, diskon, promo, metode int

    fmt.Print("Nama: ")
    fmt.Scan(&nama)

    for {
        fmt.Println("\n1.Nasi Goreng 20rb\n2.Mie Goreng 18rb\n3.Ayam Geprek 22rb\n4.Es Teh 5rb\n5.Jus Jeruk 10rb\n6.Kopi Susu 15rb")
        fmt.Print("Pilih menu: ")
        fmt.Scan(&pilihan)

        if pilihan == 1 {
            harga = 20000
        } else if pilihan == 2 {
            harga = 18000
        } else if pilihan == 3 {
            harga = 22000
        } else if pilihan == 4 {
            harga = 5000
        } else if pilihan == 5 {
            harga = 10000
        } else if pilihan == 6 {
            harga = 15000
        } else {
            fmt.Println("Menu tidak tersedia")
            continue
        }

        fmt.Print("Jumlah: ")
        fmt.Scan(&jumlah)

        if jumlah <= 0 {
            fmt.Println("Jumlah tidak valid")
            continue
        }

        total += harga * jumlah

        fmt.Print("Pesan lagi? (Y/N): ")
        fmt.Scan(&ulang)
        if ulang == "N" || ulang == "n" {
            break
        }
    }

    fmt.Println("\n1.Diskon 10% minimal 50rb\n2.Diskon 15% minimal 100rb\n3.Tanpa promo")
    fmt.Scan(&promo)

    if promo == 1 && total >= 50000 {
        diskon = total * 10 / 100
    } else if promo == 2 && total >= 100000 {
        diskon = total * 15 / 100
    }

    fmt.Println("Nama:", nama, "\nTotal:", total, "\nDiskon:", diskon, "\nBayar:", total-diskon)

    fmt.Println("\n1.Tunai\n2.Transfer\n3.E-Wallet")
    fmt.Scan(&metode)

    if metode == 1 {
        fmt.Println("Tunai")
    } else if metode == 2 {
        fmt.Println("Transfer")
    } else if metode == 3 {
        fmt.Println("E-Wallet")
    } else {
        fmt.Println("Metode tidak valid")
    }
}