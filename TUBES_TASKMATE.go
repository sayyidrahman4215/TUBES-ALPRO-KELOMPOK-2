package main

import "fmt"

const nmax = 10

type TASKMATE struct {
	id               int
	jenisTugas       string
	tingkatKesulitan string
	estimasiWaktu    int
	deskripsiTugas   string
	status           string
}
type tabData [nmax]TASKMATE

func main() {
	var dataTask, input tabData
	var jumlahTask, menu int
	var aktifitas, aktifitass, aktifitasss int
	var err error 

	//data awal
	jumlahTask = 0
	dataTask[0] = TASKMATE{
		id:               1,
		jenisTugas:       "Menyapu_lantai",
		tingkatKesulitan: "mudah",
		estimasiWaktu:    15,
		deskripsiTugas:   "Menyapu lantai ruang tamu hingga bersih",
		status:           "Belum",
	}
	dataTask[1] = TASKMATE{
		id:               2,
		jenisTugas:       "Mencuci_piring",
		tingkatKesulitan: "sedang",
		estimasiWaktu:    30,
		deskripsiTugas:   "Mencuci piring dan menempatkannya kembali ke rak",
		status:           "Belum",
	}
	dataTask[2] = TASKMATE{
		id:               3,
		jenisTugas:       "Menyiram_tanaman",
		tingkatKesulitan: "mudah",
		estimasiWaktu:    15,
		deskripsiTugas:   "Menyiram tanaman di halaman depan dan belakang rumah",
		status:           "Selesai",
	}
	dataTask[3] = TASKMATE{
		id:               4,
		jenisTugas:       "Membersihkan_kamar",
		tingkatKesulitan: "sulit",
		estimasiWaktu:    40,
		deskripsiTugas:   "Membersihkan kamar tidur termasuk merapikan lemari",
		status:           "Belum",
	}
	dataTask[4] = TASKMATE{
		id:               5,
		jenisTugas:       "Memasak_makan_siang",
		tingkatKesulitan: "sedang",
		estimasiWaktu:    60,
		deskripsiTugas:   "Memasak makan siang untuk seluruh anggota keluarga",
		status:           "Belum",
	}
	if dataTask[0].jenisTugas != "" {
		for i := 0; i < nmax; i++ {
			if dataTask[i].jenisTugas != "" {
				jumlahTask++
			}
		}
	}

	//menu utama
	menu = -1
	for menu != 0 {
		fmt.Println("===============================================================")
		fmt.Println("<<<<<<<<<<<<<<<<<<<<<<<  PILIH MENU  >>>>>>>>>>>>>>>>>>>>>>>>>>")
		fmt.Println("_______________________________________________________________")
		fmt.Println("1. Menegemen Data TASKMATE  ")
		fmt.Println("2. Search TASKMATE          ")
		fmt.Println("3. Sort TASKMATE            ")
		fmt.Println("4. Statistik TASKMATE       ")
		fmt.Println("0. Exit                  ")
		fmt.Println("===============================================================")
		fmt.Print("Masukan pilihanmu : ")
		
		_, err = fmt.Scan(&menu)
		if err != nil {
			fmt.Println("\n[ERROR] Input harus berupa angka!")
			var trash string
			fmt.Scanln(&trash) // Membersihkan sisa string dari buffer input
			menu = -1          // Reset menu agar loop terus berjalan
			continue
		}
		
		fmt.Println()
		switch menu {
		case 1:
			// Menegemen Data TASKMATE
			aktifitas = -1
			for aktifitas != 0 {
				readDataTask(dataTask, jumlahTask)
				fmt.Println("===============================================================")
				fmt.Println("<<<<<<<<<<<<<<<<<<<<<<  DAFTAR TASKMATE  >>>>>>>>>>>>>>>>>>>>>>>>>")
				fmt.Println("_______________________________________________________________")
				fmt.Println("1. ADD Data TASKMATE       ")
				fmt.Println("2. Update Data TASKMATE      ")
				fmt.Println("3. Delete Data TASKMATE      ")
				fmt.Println("0. Exit                     ")
				fmt.Println("===============================================================")
				fmt.Print("Masukan pilihanmu : ")
				
				_, err = fmt.Scan(&aktifitas)
				if err != nil {
					fmt.Println("\n[ERROR] Input harus berupa angka!")
					var trash string
					fmt.Scanln(&trash)
					aktifitas = -1
					continue
				}
				
				fmt.Println()
				switch aktifitas {
				case 1:
					addDataTugas(&dataTask, input, &jumlahTask)
				case 2:
					aktifitass = -1
					for aktifitass != 0 {
						readDataTask(dataTask, jumlahTask)
						fmt.Println("===============================================================")
						fmt.Println("<<<<<<<<<<<<<<<<<<<<<<  UPDATE TUGAS  >>>>>>>>>>>>>>>>>>>>>>>>>")
						fmt.Println("_______________________________________________________________")
						fmt.Println("1. Update Jenis Tugas         ")
						fmt.Println("2. Update Tingkat Kesulitan     ")
						fmt.Println("3. Update Estimasi Waktu     ")
						fmt.Println("4. Update Desktipsi Tugas   ")
						fmt.Println("5. Update Status Tugas")
						fmt.Println("0. Exit ")
						fmt.Println("===============================================================")
						fmt.Print("Masukan pilihanmu : ")
						
						_, err = fmt.Scan(&aktifitass)
						if err != nil {
							fmt.Println("\n[ERROR] Input harus berupa angka!")
							var trash string
							fmt.Scanln(&trash)
							aktifitass = -1
							continue
						}
						
						fmt.Println()
						switch aktifitass {
						case 1:
							updateDataTugas(&dataTask, &jumlahTask, nmax, aktifitass)
						case 2:
							updateDataTugas(&dataTask, &jumlahTask, nmax, aktifitass)
						case 3:
							updateDataTugas(&dataTask, &jumlahTask, nmax, aktifitass)
						case 4:
							updateDataTugas(&dataTask, &jumlahTask, nmax, aktifitass)
						case 5:
							updateDataTugas(&dataTask, &jumlahTask, nmax, aktifitass)
						}
					}
				case 3:
					deleteDataTugas(&dataTask, &jumlahTask)
				}
			}
		case 2:
			//search TASKMATE
			aktifitass = -1
			for aktifitass != 0 {
				fmt.Println("===============================================================")
				fmt.Println("<<<<<<<<<<<<<<<<<<  SEARCH DATA TASKMATE  >>>>>>>>>>>>>>>>>>>>>>>")
				fmt.Println("_______________________________________________________________")
				fmt.Println("1. ID TASKMATE         ")
				fmt.Println("2. Jenis TASKMATE         ")
				fmt.Println("3. Tingkat Kesulitan TASKMATE     ")
				fmt.Println("4. Estimasi Waktu TASKMATE     ")
				fmt.Println("5. Deskripsi TASKMATE   ")
				fmt.Println("6. Status TASKMATE   ")
				fmt.Println("0. Exit                  ")
				fmt.Println("===============================================================")
				fmt.Print("Masukan pilihanmu : ")
				
				_, err = fmt.Scan(&aktifitass)
				if err != nil {
					fmt.Println("\n[ERROR] Input harus berupa angka!")
					var trash string
					fmt.Scanln(&trash)
					aktifitass = -1
					continue
				}
				
				fmt.Println()
				switch aktifitass {
				case 1:
					findBinaryDataTugas(dataTask, jumlahTask, 1)
				case 2:
					findSequentDataTugas(dataTask, jumlahTask, 2)
				case 3:
					findSequentDataTugas(dataTask, jumlahTask, 3)
				case 4:
					findSequentDataTugas(dataTask, jumlahTask, 4)
				case 5:
					findBinaryDataTugas(dataTask, jumlahTask, 5)
				case 6:
					findSequentDataTugas(dataTask, jumlahTask, 6)
				}
			}
		case 3:
			// sort taskmate
			aktifitasss = -1
			for aktifitasss != 0 {
				fmt.Println("===============================================================")
				fmt.Println("<<<<<<<<<<<<<<<<<<<<<<  SHORT TASKMATE  >>>>>>>>>>>>>>>>>>>>>>>>")
				fmt.Println("_______________________________________________________________")
				fmt.Println("1. Ascending      ")
				fmt.Println("2. Descending     ")
				fmt.Println("0. Exit           ")
				fmt.Println("===============================================================")
				fmt.Print("Masukan pilihanmu : ")
				
				_, err = fmt.Scan(&aktifitasss)
				if err != nil {
					fmt.Println("\n[ERROR] Input harus berupa angka!")
					var trash string
					fmt.Scanln(&trash)
					aktifitasss = -1
					continue
				}
				
				fmt.Println()
				switch aktifitasss {
				case 1:
					aktifitasss = -1
					for aktifitasss != 0 {
						fmt.Println("===============================================================")
						fmt.Println("<<<<<<<<<<<<<<<<<<<<<<  SHORT TASKMATE  >>>>>>>>>>>>>>>>>>>>>>>>")
						fmt.Println("_______________________________________________________________")
						fmt.Println("1. Jenis TASKMATE         ")
						fmt.Println("2. Tingkat Kesulitan TASKMATE     ")
						fmt.Println("3. Estimasi Waktu TASKMATE     ")
						fmt.Println("4. Deskripsi TASKMATE   ")
						fmt.Println("5. Status TASKMATE   ")
						fmt.Println("0. Exit                  ")
						fmt.Println("===============================================================")
						fmt.Print("Masukan pilihanmu : ")
						
						_, err = fmt.Scan(&aktifitasss)
						if err != nil {
							fmt.Println("\n[ERROR] Input harus berupa angka!")
							var trash string
							fmt.Scanln(&trash)
							aktifitasss = -1
							continue
						}
						
						fmt.Println()
						switch aktifitasss {
						case 1:
							selectSortAscen(dataTask, jumlahTask, 1)
						case 2:
							selectSortAscen(dataTask, jumlahTask, 2)
						case 3:
							selectSortAscen(dataTask, jumlahTask, 3)
						case 4:
							selectSortAscen(dataTask, jumlahTask, 4)
						case 5:
							selectSortAscen(dataTask, jumlahTask, 5)
						}
					}
				case 2:
					aktifitasss = -1
					for aktifitasss != 0 {
						fmt.Println("===============================================================")
						fmt.Println("<<<<<<<<<<<<<<<<<<<<<<  SHORT TASKMATE  >>>>>>>>>>>>>>>>>>>>>>>>")
						fmt.Println("_______________________________________________________________")
						fmt.Println("1. Jenis TASKMATE         ")
						fmt.Println("2. Tingkat Kesulitan TASKMATE     ")
						fmt.Println("3. Estimasi Waktu TASKMATE     ")
						fmt.Println("4. Deskripsi TASKMATE   ")
						fmt.Println("5. Status TASKMATE   ")
						fmt.Println("0. Exit                  ")
						fmt.Println("===============================================================")
						fmt.Print("Masukan pilihanmu : ")
						
						_, err = fmt.Scan(&aktifitasss)
						if err != nil {
							fmt.Println("\n[ERROR] Input harus berupa angka!")
							var trash string
							fmt.Scanln(&trash)
							aktifitasss = -1
							continue
						}
						
						fmt.Println()
						switch aktifitasss {
						case 1:
							insertSortDescend(dataTask, jumlahTask, 1)
						case 2:
							insertSortDescend(dataTask, jumlahTask, 2)
						case 3:
							insertSortDescend(dataTask, jumlahTask, 3)
						case 4:
							insertSortDescend(dataTask, jumlahTask, 4)
						case 5:
							insertSortDescend(dataTask, jumlahTask, 5)
						}
					}
				}
			}
		case 4:
			// statistik taskmate
			statistikDataTugas(dataTask, jumlahTask)
		}
	}
}


// fungsi penolong
func readDataTask(dataTask tabData, jumlahTask int) {
	fmt.Println()
	fmt.Println("_____________________________________________________________________________________________________________________________________")
	fmt.Println("                                                                Data Tugas                                                           ")
	fmt.Println("-------------------------------------------------------------------------------------------------------------------------------------")
	fmt.Printf("%-4s %-25s %-20s %-15s %-56s %-10s\n", "NO", "Jenis Tugas", "Tingkat Kesulitan", "Estimasi", "Deskripsi", "Status")
	fmt.Println("-------------------------------------------------------------------------------------------------------------------------------------")
	for i := 0; i < jumlahTask; i++ {
		if dataTask[i].jenisTugas != "" {
			fmt.Printf("%-4d %-25s %-20s %-15s %-56s %-10s\n",
				dataTask[i].id,
				dataTask[i].jenisTugas,
				dataTask[i].tingkatKesulitan,
				fmt.Sprintf("%d menit", dataTask[i].estimasiWaktu),
				dataTask[i].deskripsiTugas,
				dataTask[i].status)
		}
	}
	fmt.Println("-------------------------------------------------------------------------------------------------------------------------------------")
	fmt.Println()
}
func readDataTaskFind(dataTask tabData, i int) {
	fmt.Printf("%-4d %-25s %-20s %-15s %-56s %-10s\n",
		dataTask[i].id,
		dataTask[i].jenisTugas,
		dataTask[i].tingkatKesulitan,
		fmt.Sprintf("%d menit", dataTask[i].estimasiWaktu),
		dataTask[i].deskripsiTugas,
		dataTask[i].status)
}
func findSequenUpdate(dataTask tabData, jumlahTask int, id int) int {
	for i := 0; i < jumlahTask; i++ {
		if dataTask[i].id == id {
			return i
		}
	}
	return -1
}
func selectSortFind(dataTask *tabData, jumlahTask int, sort int) {
	switch sort {
	case 4:
		for i := 0; i < jumlahTask-1; i++ {
			for j := i + 1; j < jumlahTask; j++ {
				if dataTask[i].estimasiWaktu > dataTask[j].estimasiWaktu {
					temp := dataTask[i]
					dataTask[i] = dataTask[j]
					dataTask[j] = temp
				}
			}
		}
		for i := 0; i < jumlahTask; i++ {
			dataTask[i].id = i + 1
		}
	case 5:
		for i := 0; i < jumlahTask-1; i++ {
			for j := i + 1; j < jumlahTask; j++ {
				if dataTask[i].deskripsiTugas > dataTask[j].deskripsiTugas {
					temp := dataTask[i]
					dataTask[i] = dataTask[j]
					dataTask[j] = temp
				}
			}
		}
		for i := 0; i < jumlahTask; i++ {
			dataTask[i].id = i + 1
		}
	case 6:
		for i := 0; i < jumlahTask-1; i++ {
			for j := i + 1; j < jumlahTask; j++ {
				if dataTask[i].status > dataTask[j].status {
					temp := dataTask[i]
					dataTask[i] = dataTask[j]
					dataTask[j] = temp
				}
			}
		}
		for i := 0; i < jumlahTask; i++ {
			dataTask[i].id = i + 1
		}
	}
}

//fungsi utama
func addDataTugas(dataTask *tabData, input tabData, jumlahTask *int) {
	var err error
	var trash string
	var selesaiValidasi bool

	fmt.Scanln(&trash)

	fmt.Println("===============================================================")
	fmt.Println("<<<<<<<<<<<<<<<<<<<<  INPUT DATA TASKMATE  >>>>>>>>>>>>>>>>>>>>>")
	fmt.Println("_______________________________________________________________")
	
	selesaiValidasi = false
	for !selesaiValidasi {
		fmt.Println("Masukan Jenis Tugas (Gunakan '_' sebagai pengganti spasi): ")
		_, err = fmt.Scanln(&input[0].jenisTugas)
		
		if err != nil {
			fmt.Println("\n[ERROR] Maaf input harus menggunakan _")
			fmt.Scanln(&trash)
			fmt.Println()
		} else {

			adaSpasi := false
			for _, karakter := range input[0].jenisTugas {
				if karakter == ' ' {
					adaSpasi = true
				}
			}

			if adaSpasi {
				fmt.Println("\n[ERROR] Maaf input harus menggunakan _")
				fmt.Scanln(&trash)
				fmt.Println()
			} else {
				selesaiValidasi = true 
			}
		}
	}
	
	selesaiValidasi = false
	for !selesaiValidasi {
		fmt.Println("Masukan Tingkat Kesulitan (mudah/sedang/sulit): ")
		fmt.Scan(&input[0].tingkatKesulitan)
		
		if input[0].tingkatKesulitan == "mudah" || input[0].tingkatKesulitan == "sedang" || input[0].tingkatKesulitan == "sulit" {
			selesaiValidasi = true 
		} else {
			fmt.Println("\n[ERROR] Input harus berupa 'mudah', 'sedang', atau 'sulit'!")
			fmt.Println()
		}
	}
	
	selesaiValidasi = false
	for !selesaiValidasi {
		fmt.Println("Masukan Estimasi Waktu (Menit): ")
		_, err = fmt.Scan(&input[0].estimasiWaktu)
		
		if err != nil {
			fmt.Println("\n[ERROR] Input harus berupa angka!")
			fmt.Scanln(&trash) 
			fmt.Println()
		} else {
			selesaiValidasi = true 
		}
	}
	
	fmt.Scanln(&trash) 
	
	fmt.Println("Masukan Deskripsi Tugas (Gunakan '_' sebagai pengganti spasi): ")
	fmt.Scanln(&input[0].deskripsiTugas)

	selesaiValidasi = false
	for !selesaiValidasi {
		fmt.Println("Masukan Status Tugas (Belum/Selesai) : ")
		fmt.Scanln(&input[0].status)
		
		if input[0].status == "Belum" || input[0].status == "Selesai" {
			selesaiValidasi = true 
		} else {
			fmt.Println("\n[ERROR] Input harus berupa 'Belum' atau 'Selesai'!")
			fmt.Println()
		}
	}

	tunasDitemukan := false
	for i := 0; i < nmax && !tunasDitemukan; i++ {
		if dataTask[i].jenisTugas == "" {
			input[0].id = *jumlahTask + 1
			dataTask[i] = input[0]
			*jumlahTask++
			tunasDitemukan = true 
		}
	}
}
func updateDataTugas(dataTask *tabData, jumlahTask *int, nmax int, update int) {
	var id, cek int
	switch update {
	case 1:
		fmt.Println("===============================================================")
		fmt.Println("<<<<<<<<<<<<<<< UPDATE DATA JENIS TUGAS >>>>>>>>>>>>>>>>>>>>>>>")
		fmt.Println("_______________________________________________________________")

		cek = -1
		for cek != 0 {
			fmt.Println("Masukan ID Tugas yang ingin diupdate : ")
			fmt.Scan(&id)

			index := findSequenUpdate(*dataTask, *jumlahTask, id)
			if index == -1 {
				fmt.Println("ID Tugas tidak ditemukan.")
				fmt.Println()
			} else {
				fmt.Println("Masukan Jenis Tugas : ")
				fmt.Scan(&dataTask[index].jenisTugas)
				fmt.Println()
				fmt.Println("Data Tugas berhasil diupdate.")
				cek = 0
				for i := 0; i < nmax; i++ {
					if dataTask[index].id == dataTask[i].id {
						dataTask[i] = dataTask[index]
						i = nmax
					}
				}
			}
		}
	case 2:
		fmt.Println("===============================================================")
		fmt.Println("<<<<<<<<<<<<< UPDATE DATA TINGKAT KESULITAN >>>>>>>>>>>>>>>>>>>")
		fmt.Println("_______________________________________________________________")

		cek = -1
		for cek != 0 {
			fmt.Println("Masukan ID Tugas yang ingin diupdate : ")
			fmt.Scan(&id)

			index := findSequenUpdate(*dataTask, *jumlahTask, id)
			if index == -1 {
				fmt.Println("ID Tugas tidak ditemukan.")
				fmt.Println()
			} else {
				fmt.Println("Masukan Tingkat Kesulitan : ")
				fmt.Scan(&dataTask[index].tingkatKesulitan)
				fmt.Println()
				fmt.Println("Data Tugas berhasil diupdate.")
				cek = 0
				for i := 0; i < nmax; i++ {
					if dataTask[index].id == dataTask[i].id {
						dataTask[i] = dataTask[index]
						i = nmax
					}
				}
			}
		}
	case 3:
		fmt.Println("===============================================================")
		fmt.Println("<<<<<<<<<<<<< UPDATE DATA ESTIMASI WAKTU >>>>>>>>>>>>>>>>>>>")
		fmt.Println("_______________________________________________________________")

		cek = -1
		for cek != 0 {
			fmt.Println("Masukan ID Tugas yang ingin diupdate : ")
			fmt.Scan(&id)

			index := findSequenUpdate(*dataTask, *jumlahTask, id)
			if index == -1 {
				fmt.Println("ID Tugas tidak ditemukan.")
				fmt.Println()
			} else {
				fmt.Println("Masukan Estimasi Waktu : ")
				fmt.Scan(&dataTask[index].estimasiWaktu)
				fmt.Println()
				fmt.Println("Data Tugas berhasil diupdate.")
				cek = 0
				for i := 0; i < nmax; i++ {
					if dataTask[index].id == dataTask[i].id {
						dataTask[i] = dataTask[index]
						i = nmax
					}
				}
			}
		}
	case 4:
		fmt.Println("===============================================================")
		fmt.Println("<<<<<<<<<<<<< UPDATE DATA DESKRIPSI TUGAS >>>>>>>>>>>>>>>>>>>")
		fmt.Println("_______________________________________________________________")

		cek = -1
		for cek != 0 {
			fmt.Println("Masukan ID Tugas yang ingin diupdate : ")
			fmt.Scan(&id)

			index := findSequenUpdate(*dataTask, *jumlahTask, id)
			if index == -1 {
				fmt.Println("ID Tugas tidak ditemukan.")
				fmt.Println()
			} else {
				fmt.Println("Masukan Deskripsi Tugas : ")
				fmt.Scan(&dataTask[index].deskripsiTugas)
				fmt.Println()
				fmt.Println("Data Tugas berhasil diupdate.")
				cek = 0
				for i := 0; i < nmax; i++ {
					if dataTask[index].id == dataTask[i].id {
						dataTask[i] = dataTask[index]
						i = nmax
					}
				}
			}
		}
	case 5:
		fmt.Println("===============================================================")
		fmt.Println("<<<<<<<<<<<<<<<< UPDATE DATA STATUS TUGAS >>>>>>>>>>>>>>>>>>>>>")
		fmt.Println("_______________________________________________________________")

		cek = -1
		for cek != 0 {
			fmt.Println("Masukan ID Tugas yang ingin diupdate : ")
			fmt.Scan(&id)

			index := findSequenUpdate(*dataTask, *jumlahTask, id)
			if index == -1 {
				fmt.Println("ID Tugas tidak ditemukan.")
				fmt.Println()
			} else {
				var statusBaru string
				selesaiValidasi := false
				
				for !selesaiValidasi {
					fmt.Println("Masukan Status Tugas (Belum/Selesai) : ")
					fmt.Scan(&statusBaru)
					
					if statusBaru == "Belum" || statusBaru == "Selesai" {
						selesaiValidasi = true
					} else {
						fmt.Println("\n[ERROR] Input harus berupa 'Belum' atau 'Selesai'!")
						fmt.Println()
					}
				}

				dataTask[index].status = statusBaru
				fmt.Println()
				fmt.Println("Data Tugas berhasil diupdate.")
				cek = 0
				for i := 0; i < nmax; i++ {
					if dataTask[index].id == dataTask[i].id {
						dataTask[i] = dataTask[index]
						i = nmax
					}
				}
			}
		}
	}
}
func deleteDataTugas(dataTask *tabData, jumlahTask *int) {
	var id int
	fmt.Println("===============================================================")
	fmt.Println("<<<<<<<<<<<<<<<<<< DELETE DATA TUGAS >>>>>>>>>>>>>>>>>>>>>>>>")
	fmt.Println("_______________________________________________________________")
	cek := -1
	for cek != 0 {
		fmt.Println("Masukan ID Tugas yang ingin dihapus : ")
		fmt.Scan(&id)
		index := findSequenUpdate(*dataTask, *jumlahTask, id)
		if index == -1 {
			fmt.Println("ID Tugas tidak ditemukan.")
		} else {
			for i := 0; i < *jumlahTask; i++ {
				if i >= index {
					dataTask[i] = dataTask[i+1]
				}
			}
			*jumlahTask--
			fmt.Println("Data Tugas berhasil dihapus.")

			for i := id - 1; i < *jumlahTask; i++ {
				dataTask[i].id = i + 1
			}
			cek = 0
		}
	}
}
func selectSortAscen(dataTask tabData, jumlahTask int, sort int) {
	switch sort {
	case 1:
		for i := 0; i < jumlahTask-1; i++ {
			for j := i + 1; j < jumlahTask; j++ {
				if dataTask[i].jenisTugas > dataTask[j].jenisTugas {
					temp := dataTask[i]
					dataTask[i] = dataTask[j]
					dataTask[j] = temp
				}
			}
		}
		for i := 0; i < jumlahTask; i++ {
			dataTask[i].id = i + 1
		}
		readDataTask(dataTask, jumlahTask)
	case 2:
		for i := 0; i < jumlahTask-1; i++ {
			for j := i + 1; j < jumlahTask; j++ {
				if dataTask[i].tingkatKesulitan > dataTask[j].tingkatKesulitan {
					temp := dataTask[i]
					dataTask[i] = dataTask[j]
					dataTask[j] = temp
				}
			}
		}
		for i := 0; i < jumlahTask; i++ {
			dataTask[i].id = i + 1
		}
		readDataTask(dataTask, jumlahTask)
	case 3:
		for i := 0; i < jumlahTask-1; i++ {
			for j := i + 1; j < jumlahTask; j++ {
				if dataTask[i].estimasiWaktu > dataTask[j].estimasiWaktu {
					temp := dataTask[i]
					dataTask[i] = dataTask[j]
					dataTask[j] = temp
				}
			}
		}
		for i := 0; i < jumlahTask; i++ {
			dataTask[i].id = i + 1
		}
		readDataTask(dataTask, jumlahTask)
	case 4:
		for i := 0; i < jumlahTask-1; i++ {
			for j := i + 1; j < jumlahTask; j++ {
				if dataTask[i].deskripsiTugas > dataTask[j].deskripsiTugas {
					temp := dataTask[i]
					dataTask[i] = dataTask[j]
					dataTask[j] = temp
				}
			}
		}
		for i := 0; i < jumlahTask; i++ {
			dataTask[i].id = i + 1
		}
		readDataTask(dataTask, jumlahTask)
	case 5:
		for i := 0; i < jumlahTask-1; i++ {
			for j := i + 1; j < jumlahTask; j++ {
				if dataTask[i].status > dataTask[j].status {
					temp := dataTask[i]
					dataTask[i] = dataTask[j]
					dataTask[j] = temp
				}
			}
		}
		for i := 0; i < jumlahTask; i++ {
			dataTask[i].id = i + 1
		}
		readDataTask(dataTask, jumlahTask)
	}
}
func insertSortDescend(dataTask tabData, jumlahTask int, sort int) {
	switch sort {
	case 1:
		for i := 1; i < jumlahTask; i++ {
			temp := dataTask[i]
			j := i
			for j > 0 && temp.jenisTugas > dataTask[j-1].jenisTugas {
				dataTask[j] = dataTask[j-1]
				j--
			}
			dataTask[j] = temp
		}
		for i := 0; i < jumlahTask; i++ {
			dataTask[i].id = i + 1
		}
		readDataTask(dataTask, jumlahTask)
	case 2:
		for i := 1; i < jumlahTask; i++ {
			temp := dataTask[i]
			j := i
			for j > 0 && temp.tingkatKesulitan > dataTask[j-1].tingkatKesulitan {
				dataTask[j] = dataTask[j-1]
				j--
			}
			dataTask[j] = temp
		}
		for i := 0; i < jumlahTask; i++ {
			dataTask[i].id = i + 1
		}
		readDataTask(dataTask, jumlahTask)
	case 3:
		for i := 1; i < jumlahTask; i++ {
			temp := dataTask[i]
			j := i
			for j > 0 && temp.estimasiWaktu > dataTask[j-1].estimasiWaktu {
				dataTask[j] = dataTask[j-1]
				j--
			}
			dataTask[j] = temp
		}
		for i := 0; i < jumlahTask; i++ {
			dataTask[i].id = i + 1
		}
		readDataTask(dataTask, jumlahTask)
	case 4:
		for i := 1; i < jumlahTask; i++ {
			temp := dataTask[i]
			j := i
			for j > 0 && temp.deskripsiTugas > dataTask[j-1].deskripsiTugas {
				dataTask[j] = dataTask[j-1]
				j--
			}
			dataTask[j] = temp
		}
		for i := 0; i < jumlahTask; i++ {
			dataTask[i].id = i + 1
		}
		readDataTask(dataTask, jumlahTask)
	case 5:
		for i := 1; i < jumlahTask; i++ {
			temp := dataTask[i]
			j := i
			for j > 0 && temp.status > dataTask[j-1].status {
				dataTask[j] = dataTask[j-1]
				j--
			}
			dataTask[j] = temp
		}
		for i := 0; i < jumlahTask; i++ {
			dataTask[i].id = i + 1
		}
		readDataTask(dataTask, jumlahTask)
	}
}
func findSequentDataTugas(dataTask tabData, jumlahTask int, search int) {
	var cek int
	switch search {
	case 2:
		var jenisTugas string
		min := 0
		fmt.Print("Masukkan jenis taskmate yang dicari: ")
		fmt.Scan(&jenisTugas)
		for i := 0; i < jumlahTask; i++ {
			if dataTask[i].jenisTugas == jenisTugas {
				if min < 1 {
					fmt.Println()
					fmt.Println("_____________________________________________________________________________________________________________________________________")
					fmt.Println("                                                                Data Tugas                                                           ")
					fmt.Println("-------------------------------------------------------------------------------------------------------------------------------------")
					fmt.Printf("%-4s %-25s %-20s %-15s %-56s %-10s\n", "NO", "Jenis Tugas", "Tingkat Kesulitan", "Estimasi", "Deskripsi", "Status")
					fmt.Println("-------------------------------------------------------------------------------------------------------------------------------------")
				}
				min = 1
				readDataTaskFind(dataTask, i)
				cek++
			}
		}
		if cek == 0 {
			fmt.Println()
			fmt.Println("                  Data Paket tidak ditemukan!!                 ")
			fmt.Println()
		} else {
			fmt.Println("_____________________________________________________________________________________________________________________________________")
			fmt.Println()
		}
	case 3:
		var tingkatKesulitan string
		fmt.Print("Masukkan tingkat kesulitan yang dicari: ")
		fmt.Scan(&tingkatKesulitan)
		min := 0
		for i := 0; i < jumlahTask; i++ {
			if dataTask[i].tingkatKesulitan == tingkatKesulitan {
				if min < 1 {
					fmt.Println()
					fmt.Println("_____________________________________________________________________________________________________________________________________")
					fmt.Println("                                                                Data Tugas                                                           ")
					fmt.Println("-------------------------------------------------------------------------------------------------------------------------------------")
					fmt.Printf("%-4s %-25s %-20s %-15s %-56s %-10s\n", "NO", "Jenis Tugas", "Tingkat Kesulitan", "Estimasi", "Deskripsi", "Status")
					fmt.Println("-------------------------------------------------------------------------------------------------------------------------------------")
				}
				min = 1
				readDataTaskFind(dataTask, i)
				cek++
			}
		}

		if cek == 0 {
			fmt.Println()
			fmt.Println("                  Data Paket tidak ditemukan!!                 ")
			fmt.Println()
		} else {
			fmt.Println("_____________________________________________________________________________________________________________________________________")
			fmt.Println()
		}
	case 4:
		var estimasi int
		fmt.Print("Masukkan estimasi waktu yang dicari: ")
		fmt.Scan(&estimasi)
		min := 0
		for i := 0; i < jumlahTask; i++ {
			if dataTask[i].estimasiWaktu == estimasi {
				if min < 1 {
					fmt.Println()
					fmt.Println("_____________________________________________________________________________________________________________________________________")
					fmt.Println("                                                                Data Tugas                                                           ")
					fmt.Println("-------------------------------------------------------------------------------------------------------------------------------------")
					fmt.Printf("%-4s %-25s %-20s %-15s %-56s %-10s\n", "NO", "Jenis Tugas", "Tingkat Kesulitan", "Estimasi", "Deskripsi", "Status")
					fmt.Println("-------------------------------------------------------------------------------------------------------------------------------------")
				}
				min = 1
				readDataTaskFind(dataTask, i)
				cek++
			}
		}

		if cek == 0 {
			fmt.Println()
			fmt.Println("                  Data Paket tidak ditemukan!!                 ")
			fmt.Println()
		} else {
			fmt.Println("_____________________________________________________________________________________________________________________________________")
			fmt.Println()
		}
	case 6:
		var status string
		fmt.Print("Masukkan status yang dicari: ")
		fmt.Scan(&status)
		min := 0
		for i := 0; i < jumlahTask; i++ {
			if dataTask[i].status == status {
				if min < 1 {
					fmt.Println()
					fmt.Println("_____________________________________________________________________________________________________________________________________")
					fmt.Println("                                                                Data Tugas                                                           ")
					fmt.Println("-------------------------------------------------------------------------------------------------------------------------------------")
					fmt.Printf("%-4s %-25s %-20s %-15s %-56s %-10s\n", "NO", "Jenis Tugas", "Tingkat Kesulitan", "Estimasi", "Deskripsi", "Status")
					fmt.Println("-------------------------------------------------------------------------------------------------------------------------------------")
				}
				min = 1
				readDataTaskFind(dataTask, i)
				cek++
			}
		}

		if cek == 0 {
			fmt.Println()
			fmt.Println("                  Data Paket tidak ditemukan!!                 ")
			fmt.Println()
		} else {
			fmt.Println("_____________________________________________________________________________________________________________________________________")
			fmt.Println()
		}
	}
}
func findBinaryDataTugas(dataTask tabData, jumlahTask int, search int) {
	var first, last, mid int
	var test bool
	switch search {
	case 1:
		var id int
		selectSortFind(&dataTask, jumlahTask, 6)
		fmt.Print("Masukan id yang dicari: ")
		fmt.Scan(&id)

		first = 0
		last = jumlahTask - 1
		for first <= last && !test {
			mid = (first + last) / 2
			if dataTask[mid].id == id {
				fmt.Println()
				fmt.Println("_____________________________________________________________________________________________________________________________________")
				fmt.Println("                                                                Data Tugas                                                           ")
				fmt.Println("-------------------------------------------------------------------------------------------------------------------------------------")
				fmt.Printf("%-4s %-25s %-20s %-15s %-56s %-10s\n", "NO", "Jenis Tugas", "Tingkat Kesulitan", "Estimasi", "Deskripsi", "Status")
				fmt.Println("-------------------------------------------------------------------------------------------------------------------------------------")
				readDataTaskFind(dataTask, mid)
				first = 1
				last = 2
				test = true
			} else if dataTask[mid].id < id {
				first = mid + 1
			} else if dataTask[mid].id > id {
				last = mid - 1
			}
		}
		if test == false {
			fmt.Println()
			fmt.Println("                  Data Paket tidak ditemukan!!                 ")
			fmt.Println()
		} else {
			fmt.Println("_____________________________________________________________________________________________________________________________________")
			fmt.Println()
		}
	case 5:
		var deskripsi string
		selectSortFind(&dataTask, jumlahTask, 6)
		fmt.Print("Masukan deskripsi yang dicari: ")
		fmt.Scan(&deskripsi)

		first = 0
		last = jumlahTask - 1
		for first <= last && !test {
			mid = (first + last) / 2
			if dataTask[mid].deskripsiTugas == deskripsi {
				fmt.Println()
				fmt.Println("_____________________________________________________________________________________________________________________________________")
				fmt.Println("                                                                Data Tugas                                                           ")
				fmt.Println("-------------------------------------------------------------------------------------------------------------------------------------")
				fmt.Printf("%-4s %-25s %-20s %-15s %-56s %-10s\n", "NO", "Jenis Tugas", "Tingkat Kesulitan", "Estimasi", "Deskripsi", "Status")
				fmt.Println("-------------------------------------------------------------------------------------------------------------------------------------")
				readDataTaskFind(dataTask, mid)
				first = 1
				last = 2
				test = true
			} else if dataTask[mid].deskripsiTugas < deskripsi {
				first = mid + 1
			} else if dataTask[mid].deskripsiTugas > deskripsi {
				last = mid - 1
			}
		}
		if test == false {
			fmt.Println()
			fmt.Println("                  Data Paket tidak ditemukan!!                 ")
			fmt.Println()
		} else {
			fmt.Println("_____________________________________________________________________________________________________________________________________")
			fmt.Println()
		}
	}
}
func statistikDataTugas(dataTask tabData, jumlahTask int) {
	var totalTugas, tugasSelesai, tugasBelumSelesai, temp, rataRata int
	for i := 0; i < jumlahTask; i++ {
		totalTugas++
		if dataTask[i].status == "Selesai" {
			tugasSelesai++
		} else {
			tugasBelumSelesai++
		}
		if dataTask[i].estimasiWaktu != 0 {
			temp = temp + dataTask[i].estimasiWaktu
			rataRata = temp / totalTugas

		}
	}
	fmt.Println("===============================================================")
	fmt.Println("<<<<<<<<<<<<<<<<<<<<<<  STATISTIK TASKMATE  >>>>>>>>>>>>>>>>>>>>>>>>")
	fmt.Println("_______________________________________________________________")
	fmt.Printf("Total Tugas: %d\n", totalTugas)
	fmt.Printf("Tugas Selesai: %d\n", tugasSelesai)
	fmt.Printf("Tugas Belum Selesai: %d\n", tugasBelumSelesai)
	fmt.Printf("Rata-rata estimasi waktu: %d menit\n", rataRata)
	fmt.Println("===============================================================")
	fmt.Println()
}
