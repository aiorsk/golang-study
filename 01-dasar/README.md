# ***Catatan Go-lang dasar***
---

## ***1. Syntax, Comments, Variabel***

###   ***Syntax***

***Syntax Dasar***

Syntax atau sintaks di go itu dasarnya ada 4 :

- Package declaration (deklarasi paket)

- Import packages (impor paket)

- Function (Fungsi)

- Statement dan expressions 

Simpelnya lihat contoh :

``````package main
import "fmt"

func main() {
  fmt.Println("Hello World!")
}``````


**Line 1:*** Dalam Go-lang, setiap program itu dianggep sebagai bagian dari paket. Simpelnya paket itu kayak folder atau wadah buat ngelompokin file-file kode yang saling berhubungan biar rapi dan gampang dipakai ulang. Untuk `package main`, ini adalah package khusus buat ngejalanin programnya. Jadi pas dijalanin, Go melihat `package main` dan ada fungsi `main ()` di dalamnya, dia jadi tahu kalo ini adalah awal dari progamnya.

***Line 2:*** `import fmt` itu berguna buat ngeimport files yang ada di dalam paket `fmt`, salah satu contohnya adalah `fmt.Println()` yang gunanya untuk ngeprint nilai atau kata ke console.

***Line 3:*** Kosong. Mirip seperti C++, Go gak peduli sama enter/space. Jadinya kita bisa ngegunainnya biar programnya lebih terbaca.

***Line 4:*** `func main() {}` adalah fungsi. Perintah apapun di dalam `{}` akan di jalankan.

***Line 5:*** Seperti yang sudah dijelaskan sebelumnya, `fmt.Println()` adalah salah satu fungsi dari `fmt`. Gunanya untuk ngeprint text atau nilai dari variabel apapun di dalam tanda kurung `()`. Di contoh ini, karena di dalam tanda kurung isinya `("Hello World!")`, maka yang text yang keprint nanti adalah `Hello World!` di console.

***Statements***

Simpelnya, `fmt.Println("Hello World!")` adalah statement atau perintah.

Di dalam Go, statements atau perintah dipisahkan dengan tanda `;`. Namun saat kamu menekan enter, tanda `;` ini akan hilang dari sourcecode.

Salah satu detail penting yang harus diketahui juga adalah tanda kurung `{` tidak boleh berada di awal line, karena fungsi akan eror jika ditulis seperti itu. 


***Compact Code***

Karena Go ga peduli sama space/enter, kamu jadi bisa nulis kode dalam satu baris. Contohnya seperti :

`package main; import "fmt"; func main() { fmt.Println("Hello World!");}`

Walaupun bisa, cuma tidak disarankan karena dengan menulis kode seperti ini sulit untung dimengerti dan dipahami.

---


##    ***Comments***

Comment adalah kata2 atau kode yang tidak akan dieksekusi. Gunanya cuman sebagai penjelas atau penanda, atau bahkan anda juga bisa menggunakannya untuk menyimpan kode untuk digunakan nanti.


Comment di go dapat ditulis dengan `//`. Jika commentnya mau banya barisnya, gunakan `/*` pada awalan dan gunakan `*/` pada akhirannya. 

---


## ***Variabel***

Dalam Go, ada banyak jenis variabel yang bisa digunakan. Beberapa contohnya adalah :

`int` - menyimpan nilai angka bulat, seperti 123 atau -123

`float32` - menyimpan nilai angka desimal, seperti 6,7 atau -6,7

`string` - menyimpan teks, seperti "Samlekom".

`bool` - menyimpan nilai hanya dalam 2 jenis, true atau false.


