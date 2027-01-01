package main

import "fmt"

// Ini adalah comment, code di bawah ini akan mencetak "Hello, World!" ke console.
func main() {
	fmt.Println("Hello, World!")
	// fmt.Println("Hello, Console!")

	/* ini adalah contoh
	   comment multi-line.
	*/

	// Variabel

	// var variableName type = value // Ini adalah contoh deklarasi variabel dengan tipe data dan nilai awal.
	// variableName := value // Ini adalah contoh deklarasi variabel dengan tipe data yang ditentukan secara otomatis oleh Go.

	var a string = "Kepompong"
	var b int = 10
	c := 20

	fmt.Println(a) // Output: Kepompong
	fmt.Println(b) // Output: 10
	fmt.Println(c) // Output: 20

	// Deklarasi variabel dengan bentuk blok
	var (
		d int
		e int    = 1
		f string = "Hello"
	)

	fmt.Println(d) // Output: 0 (nilai default untuk tipe int)
	fmt.Println(e) // Output: 1
	fmt.Println(f) // Output: Hello

	// Konstanta
	const g string = "Ini adalah konstanta" // Konstanta tidak dapat diubah nilainya setelah dideklarasikan.
	fmt.Println(g)                          // Output: Ini adalah konstanta

	// Fungsi Output
	fmt.Print(g, "|ini bukan konstanta")                               // Output: Ini adalah konstanta, dan wajib diikuti dengan newline (\n) jika ingin pindah ke baris berikutnya.
	fmt.Println("Ini", "adalah", "contoh", "fungsi", "Println")        // Output: Ini adalah contoh fungsi Println, otomatis menambahkan spasi dan pindah ke baris berikutnya.
	fmt.Printf("Ini adalah contoh fungsi Printf dengan format: %v", b) // Output: Ini adalah contoh fungsi Printf dengan format %v.

}
