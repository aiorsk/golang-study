# **Catatan Go-lang dasar**

## **1. Syntax**

Syntax atau sintaks di go itu dasarnya ada 4 :

- Package declaration (deklarasi paket)

- Import packages (impor paket)

- Function (Fungsi)

- Statement dan expressions 

Simpelnya lihat contoh :

```go
package main
import "fmt"

func main() {
  fmt.Println("Hello World!")
}
```


**Line 1:** Dalam Go-lang, setiap program itu dianggep sebagai bagian dari paket. Simpelnya paket itu kayak folder atau wadah buat ngelompokin file-file kode yang saling berhubungan biar rapi dan gampang dipakai ulang. Untuk `package main`, ini adalah package khusus buat ngejalanin programnya. Jadi pas dijalanin, Go melihat `package main` dan ada fungsi `main ()` di dalamnya, dia jadi tahu kalo ini adalah awal dari progamnya.

**Line 2:** `import fmt` itu berguna buat ngeimport files yang ada di dalam paket `fmt`, salah satu contohnya adalah `fmt.Println()` yang gunanya untuk ngeprint nilai atau kata ke console.

**Line 3:** Kosong. Mirip seperti C++, Go gak peduli sama enter/space. Jadinya kita bisa ngegunainnya biar programnya lebih terbaca.

**Line 4:** `func main() {}` adalah fungsi. Perintah apapun di dalam `{}` akan di jalankan.

**Line 5:** Seperti yang sudah dijelaskan sebelumnya, `fmt.Println()` adalah salah satu fungsi dari `fmt`. Gunanya untuk ngeprint text atau nilai dari variabel apapun di dalam tanda kurung `()`. Di contoh ini, karena di dalam tanda kurung isinya `("Hello World!")`, maka yang text yang keprint nanti adalah `Hello World!` di console.

---


### **Statements**

Simpelnya, `fmt.Println("Hello World!")` adalah statement atau perintah.

Di dalam Go, statements atau perintah dipisahkan dengan tanda `;`. Namun saat kamu menekan enter, tanda `;` ini akan hilang dari sourcecode.

Salah satu detail penting yang harus diketahui juga adalah tanda kurung `{` tidak boleh berada di awal line, karena fungsi akan eror jika ditulis seperti itu. 


### **Compact Code**

Karena Go ga peduli sama space/enter, kamu jadi bisa nulis kode dalam satu baris. Contohnya seperti :

`package main; import "fmt"; func main() { fmt.Println("Hello World!");}`

Walaupun bisa, cuma tidak disarankan karena dengan menulis kode seperti ini sulit untung dimengerti dan dipahami.

---


##   **2. Comments**

Comment adalah kata2 atau kode yang tidak akan dieksekusi. Gunanya cuman sebagai penjelas atau penanda, atau bahkan anda juga bisa menggunakannya untuk menyimpan kode untuk digunakan nanti.


Comment di go dapat ditulis dengan `//`. Jika commentnya mau banya barisnya, gunakan `/*` pada awalan dan gunakan `*/` pada akhirannya. 

---


## **3. Variabel**

Dalam Go, ada banyak jenis variabel yang bisa digunakan. Beberapa contohnya adalah :

`int` - menyimpan nilai angka bulat, seperti 123 atau -123

`float32` - menyimpan nilai angka desimal, seperti 6.7 atau -6.7

`string` - menyimpan teks, seperti "Samlekom".

`bool` - menyimpan nilai hanya dalam 2 jenis, true atau false.

### **Deklarasi Variabel**

Dalam Go, deklarasi bisa dilakukan dengan dua cara. Yaitu menggunakan `var` atau menggunakan `:=`

Perbedaan `var` dan `:=`

| Tipe | Perbedaan | Contoh Penggunaan |
| --- | --- | --- |
| `var` | `var` bisa digunakan di luar fungsi  | `var variableName type = value` |
| `:=` | `:=` tidak harus menulis tipe datanya, tetapi harus digunakan di dalam fungsi | `variableName := value` |

Jika kita menggunakan var, kita bisa menulis tipe datanya (dan wajib ditulis kalau belum dikasih nilai awal). Namun `var` dapat kita gunakan di luar fungsi. Bahkan untuk memudahkan, kita dapat membuat deklarasinya menjadi bentuk blok seperti ini :

```go
var (
    a int // Akan membuat variabel a bertipe int dan karena tidak dikasih value, maka nilai value nya akan menjadi nilai value default nya int yaitu 0
    b int = 1 // Akan membuat variabel b bertipe int dengan value 1
    c string = "Hello" // Akan membuat variabel c bertipe string dengan text "Hello"
)
```

Jika kita menggunakan `:=` tanpa tipe datanya, nanti Go sendiri akan menentukan tipe datanya. Contohnya jika anda menulis `a := 1`, maka variabel `a` akan otomatis menjadi tipe data `int`. Namun jika kita menggunakan `:=`, kita wajib menulisnya di dalam sebuah fungsi. Contohnya :

```go
func main() {
    a := 0
    b := 1
    c := "Hello"
}
```
---


### **Deklarasi Berbarengan**

Jadi di Go, variabel bisa di deklarasi berbarengan. Dengan cara :

`var a, b, c, d int = 1, 2, 4, 7`

Kalau tipe data tidak disebutkan, kita mendeklarasikan variabel dengan tipe yang berbeda.

```go
var a, b = 6, "Hello"
c, d := 7, "Samlekom"
```

---


## **4. Konstanta**

Jika kamu punya variabel yang tidak boleh berubah nilainya, kamu bisa menggunakan keyword `const`. Simpelnya ini membuat sebuah variabel menjadi READ-ONLY dan tidak dapat diubah-ubah, literally arti dari kata konstanta. 

Konstanta dapat ditulis seperti ini :

`const CONSTNAME type = value`

`CONSTNAME` itu namanya, `type` itu tipe variabelnya, `value` ya nilainya.

`const` dapat di deklarasi di dalam, dan di luar fungsi. Kau juga bisa saja tidak menuliskan `type` variabelnya, jadi langsung `const CONSTNAME = value`. Lalu sama seperti `var`, kamu bisa mendeklarasikan `const` dalam bentuk blok biar cepet dan rapih. Contohnya :

```go
const (
    g int = 67
    h = 3.14
    i = "Halo"
)
```

## **5. Output**

Dalam Go, ada beberapa fungsi output. Apa itu fungsi output? 

Fungsi output(atau Output Functions) itu gampangnya fungsi-fungsi bawaan di bahasa pemrograman buat nampilin teks atau nilai ke layar (biasanya ke terminal atau console).

Di Go, fungsi-fungsi ini ada di dalam package `fmt`. Makanya tadi di awal kita memasukan package `fmt` dengan cara `import "fmt"`.

Kenapa perlu fungsi khusus? Karena kode yang jalan di belakang layar nggak bakal kelihatan hasilnya sama kamu kalau nggak disuruh "cetak" ke layar.

Di Go, ada 3 fungsi output utama dan masing-masing mempunyai keunggulan dan kekurangannya sendiri sesuai dengan kebutuhan.

Diantaranya ada :

- `Print()` 
    - Mencetak string, atau nilai dari sebuah variabel. Perbedaannya dari yang lain adalah `Print()` hanya mencetak dari variabel tersebut plek-ketiplek. Maksudnya ya singkatnya `Print()` bakal ngeprint sesuai yang dia terima, kalo anda tulisnya `Print(a, b)` dimana variabel `a` itu nilainya 6 dan variabel `b` itu string berisi `Hello`, outputnya yang keluar cuman `6Hello` tanpa spasi. Kalo mau ada spasinya, kamu harus nambahin `" "` secara manual. Lalu kalo mau pindah baris/enter, kamu harus nambahin `\n` secara manual.
- `Println()`
    - Sama seperti `Print()`, fungsi `Println()` juga mencetak string atau nilai dari sebuah variabel. Perbedaannya adalah `Println()` lebih praktis, fungsi ini langsung mencetak nilainya dengan spasi otomatis dan memindahkan baris/enter setelah outputnya. Simpelnya kalo anda nulisnya `Println("Hello", "World")` outputnya yang keluar adalah `Hello World` dengan pindah baris/enter setelahnya.
- `Printf()`
    - Sama persis seperti `Print()`, dia hanya mencetak variabel tanpa spasi dan enter otomatis. Perbedaan utamanya adalah kamu bisa menambahkan formatting dan ikut memprintnya. Contoh format yang ada adalah `%v` yang gunanya untuk menampilkan value dari sebuah variabel langsung tanpa keluar dari string. Jadi kalo kamu punya variabel `A = 10` dan kamu menjalankan perintah `Printf("Nilai dari variabel ini adalah %v\n", A)`, output yang keluar adalah `Nilai dari variabel ini adalah 10` dengan enter setelahnya. Lihat bagaimana `%v` berubah jadi `10`? Itu namanya formatting, dan ada banyak format yang bisa kamu gunakan. Untuk selengkapnya cek *https://www.w3schools.com/go/go_formatting_verbs.php*.


Mungkin kalo kamu coba ngetik `Print()` doang atau kalo kamu liat contohnya, kamu nyadar kalo kita wajib nulis `fmt` diawalnya. Simpelnya itu bekerja buat ngasih tau kalo fungsi `Print()` itu ada di package mana, inget kan kalo di awal kita udah `import "fmt"`? Iya itu simpelnya fmt di awal fungsi gunanya buat ngasih tau kalo *Eh itu fungsinya ada di package `fmt`.* 

 Nah sebenarnya bisa sih diganti agar kita gak harus nulis `fmt` setiap awal fungsi. Misalnya kamu mau ubah kata `fmt`-nya jadi `f`, ya di awal kamu ubah 
 
 `import "fmt"` jadi `import f "fmt"` 
 
 Jadi program tau kalo `f` itu maksudnya package `fmt`, karena begitu kamu bisa aja langsung nulis `f.Print()` dan programnya harusnya gak error. 

Atau kalo kamu males untuk nulis apa-apa, kamu bisa aja nulis `import . "fmt"`. Jadi nanti kalo kamu nulis `Print()`, program udah tau kalo itu diambilnya dari package `fmt`.

---


## **6. Tipe Data**

Mengetahui tipe data itu penting dalam dunia pemrograman. Makanya penting buat tau apa  saja tipe-tipe data yang ada.

Di dalam Go, data variabel itu bersifat statis. Jadi kalau sebuah variabel sudah ditentukan tipe variabelnya, variabel itu hanya bisa menyimpan data dengan tipe tersebut.

Go pada dasarnya memiliki 3 tipe data :

- ***bool***
    - Tipe data ***bool*** atau ***boolean*** adalah sebuah tipe data yang hanya bisa menyimpan data dalam bentuk biner yaitu `True` atau `False`.
- ***Numeric***
    - Tipe data ***Numeric*** adalah sebuah tipe data yang menyimpan data dalam bentuk angka. Contohnya ada `interger`, `float32`, dan `complex`.
- ***string***
    - Tipe data ***string*** adalah sebuah tipe data yang menyimpan data dalam bentuk sebuah huruf/kata. 
    