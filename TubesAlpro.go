package main

import "fmt"

const NMAX = 100

type emosi struct {
	skor      int
	desc, tgl string
}

type tugas struct {
	nama, tgll string
	durasi     int
	prioritas  bool
}

type tabEmosi [NMAX]emosi
type tabTugas [NMAX]tugas

func createEmosi(A *tabEmosi, n *int) {
	fmt.Printf("\nMasukkan Skor Emosimu disini!\nSkala 1 - 10 ( 1 = buruk; 10 = sangat baik )\n")
	fmt.Scan(&A[*n].skor)
	fmt.Printf("\nDeskripsiin gimana perasaanmu:\n")
	fmt.Scan(&A[*n].desc)
	fmt.Printf("\nMasukkin Tanggal (DD-MM-YY):\n")
	fmt.Scan(&A[*n].tgl)

	*n++
	fmt.Printf("\nBerhasil tambah data baru!\n")
}

func readEmosi(A tabEmosi, n int) {
	var i int

	fmt.Printf("\n No. || Tanggal  || Skor || Perasaan ||")
	fmt.Printf("\n=======================================")
	for i = 0; i < n; i++ {
		fmt.Printf("\n %d. %12s %5d %10s", i+1, A[i].tgl, A[i].skor, A[i].desc)
	}
	fmt.Printf("\n=======================================\n")
}

func updateEmosi(A *tabEmosi, n int) {
	var x, i int

	readEmosi(*A, n)
	fmt.Printf("\nPilih data yang mau diubah:\n")
	fmt.Scan(&x)

	i = x - 1

	if x > 0 && x < n {
		fmt.Print("\nMasukin data baru disini!\nSkor Emosi (1-10)\n")
		fmt.Scan(&A[i].skor)
		fmt.Printf("\nPerasaanmu?\n")
		fmt.Scan(&A[i].desc)
		fmt.Printf("\nUpdate data berhasil!\n")
	} else {
		fmt.Printf("\nData tidak ditemukan!\n")
	}
}

func deleteEmosi(A *tabEmosi, n *int) {
	var no, i int

	readEmosi(*A, *n)
	fmt.Printf("\nPilih data yang mau di-delete!\n")
	fmt.Scan(&no)

	for i = no - 1; i < *n-1; i++ {
		A[i] = A[i+1]
	}
	*n--
	fmt.Printf("\nData berhasil di-delete!\n")
}

func createTugas(B *tabTugas, m *int) {
	fmt.Printf("\nAda tugas apa aja nih?\nNama tugas?\n")
	fmt.Scan(&B[*m].nama)
	fmt.Printf("\nIni termasuk tugas prioritas bukan? (Iya/Bukan)\n")
	fmt.Scan(&B[*m].prioritas)
	fmt.Printf("\nBerapa lama ngerjain tugasnya?\n")
	fmt.Scan(&B[*m].durasi)
	fmt.Printf("Tanggal pengerjaan tugas? (DD-MM-YY)\n")
	fmt.Scan(&B[*m].tgll)

	*m++
	fmt.Printf("\nData baru berhasil ditambah!\n")
}

func readTugas(B tabTugas, m int) {
	var i int

	fmt.Printf("\n No. || Tanggal || Nama Tugas || Prioritas? || Lama pengerjaan ||")
	fmt.Printf("\n===================================================================")

	for i = 0; i < m; i++ {
		fmt.Printf("\n %d. %12s %10s %13t %15d", i+1, B[i].tgll, B[i].nama, B[i].prioritas, B[i].durasi)
	}
	fmt.Printf("\n====================================================================\n")
}

func updateTugas(B *tabTugas, m int) {
	var no, i int

	fmt.Printf("\nTugas nomor berapa yang mau diganti?\n")
	fmt.Scan(&no)

	i = no - 1
	if i > 0 && i < m {
		fmt.Printf("\nUpdate nama tugas:\n")
		fmt.Scan(&B[i].nama)
		fmt.Printf("\nUpdate status prioritas")
		fmt.Scan(&B[i].prioritas)
		fmt.Printf("\nUpdate durasi pengerjaan\n")
		fmt.Scan(&B[i].durasi)
	} else {
		fmt.Printf("\nData ga ada!\n")
	}
}

func deleteTugas(B *tabTugas, m *int) {
	var no, j int

	fmt.Printf("\nPilih data yang mau di-delete\n")
	fmt.Scan(&no)

	readTugas(*B, *m)
	for j = no - 1; j < *m-1; j++ {
		B[j] = B[j+1]
	}
	*m--
	fmt.Printf("\nData berhasil di-delete!\n")
}

func sSort(B *tabTugas, m int, berdasarkan string) {
	var i, j, idx int
	for i = 0; i < m-1; i++ {
		idx = i
		for j = i + 1; j < m; j++ {
			if berdasarkan == "prioritas" {
				if B[j].prioritas && !B[idx].prioritas {
					idx = j
				}
			} else if berdasarkan == "waktu" {
				if B[j].durasi < B[idx].durasi {
					idx = j
				}
			}
		}
		B[i], B[idx] = B[idx], B[i]
	}
	fmt.Println("\n[Selection Sort] Data berhasil diurutkan!")
}

func iSort(B *tabTugas, m int, berdasarkan string) {
	var i, j int
	var key tugas
	for i = 1; i < m; i++ {
		key = B[i]
		j = i - 1

		if berdasarkan == "prioritas" {
			for j >= 0 && (!B[j].prioritas && key.prioritas) {
				B[j+1] = B[j]
				j--
			}
		} else if berdasarkan == "waktu" {
			for j >= 0 && B[j].durasi > key.durasi {
				B[j+1] = B[j]
				j--
			}
		}
		B[j+1] = key
	}
	fmt.Println("\n[Insertion Sort] Data berhasil diurutkan!")
}

func main() {
	var dataEmosi tabEmosi
	var dataTugas tabTugas
	var nEmosi, opsiEmosi, nTugas, opsiTugas, layanan int
	var aktif bool

	nEmosi = 0
	aktif = true

	fmt.Printf("\nSelamat Datang di MindFlow!\nAplikasi Asisten Virtual Kesehatan Mental dan Produktiivtas!\n")
	for aktif {
		fmt.Printf("\nPilih layanan:\n1. Suasana Hatimu\n2. Catat Tugas\n3. Cari Data\n5. About MindFlow\n0. Keluar Aplikasi\n-> ")
		fmt.Scan(&layanan)

		if layanan == 1 {
			fmt.Printf("\nLayanan Suasana Hati\nApa yang mau kamu lakuin?\n1. Tambah Data Suasana Hati\n2. Ubah Data\n3. Lihat data\n4. Hapus data\nPilih Opsi: ")
			fmt.Scan(&opsiEmosi)

			if opsiEmosi == 1 {
				createEmosi(&dataEmosi, &nEmosi)
			} else if opsiEmosi == 2 {
				updateEmosi(&dataEmosi, nEmosi)
			} else if opsiEmosi == 3 {
				readEmosi(dataEmosi, nEmosi)
			} else if opsiEmosi == 4 {
				deleteEmosi(&dataEmosi, &nEmosi)
			}

		} else if layanan == 2 {
			fmt.Printf("\nLayanan Pencatatan Tugas!\nBanyak tugas nih..\n1. Tambah catatan\n2. Ubah catatan\n3. Lihat catatan\n4. Hapus catatan\nPilih opsi: ")
			fmt.Scan(&opsiTugas)

			if opsiTugas == 1 {
				createTugas(&dataTugas, &nTugas)
			} else if opsiTugas == 2 {
				updateTugas(&dataTugas, nTugas)
			} else if opsiTugas == 3 {
				readTugas(dataTugas, nTugas)
			} else if opsiTugas == 4 {
				deleteTugas(&dataTugas, &nTugas)
			} else if opsiTugas == 5 {
				fmt.Printf("\n Pilih opsi pengurutan data\n->\nInsertion Sort")
				sSort(&dataTugas, nTugas, "waktu")
			}

		} else if layanan == 5 {
			fmt.Printf("\nMindFlow adalah aplikasi asisten virtual untuk membantu keseimbangan emosional dan efisiensi kerjamu. \nData utama yang digunakan adalah data catatan suasana hati, daftar tugas harian, dan riwayat percakapan. \nAplikasi MindFlow diperuntukkan bagi siapa saja yang ingin menjaga kesejahteraan mental, terutama bagi mahasiswa dan pekerja kantoran!\n")
		} else if layanan == 0 {
			aktif = false
			fmt.Printf("\nTerimakasih sudah berbagi cerita bersama kami!")
		}
	}
}