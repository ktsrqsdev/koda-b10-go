package FileReader

import "fmt"

func Test(path string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Panic:", r)
			fmt.Println("Continue...")
		}
	}()
	content, err := FileReader(path)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Isi file:", content)
}