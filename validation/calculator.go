package validation

import "fmt"

func Calculator() {
	var hrgbarang int
	var bayar int
	var kembali int

	fmt.Print("Masukkan harga barang: ")
	fmt.Scan(&hrgbarang)

	fmt.Print("Masukkan uang pembeli: ")	
	fmt.Scan(&bayar)

	kembali = bayar - hrgbarang
	kurang := hrgbarang - bayar

	if bayar >= hrgbarang {
		fmt.Println("[SISTEM]: Transaksi Berhasil. Kembalian Anda:", kembali)
	} else {
		fmt.Println("[SISTEM]: Transaksi Ditolak! Uang kurang:", kurang)
	}
}
