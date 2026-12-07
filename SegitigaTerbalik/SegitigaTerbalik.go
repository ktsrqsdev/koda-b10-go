package SegitigaTerbalik

import (

	"fmt"

)

func SegitigaTerbalik(iTinggi uint) uint {
	for i := iTinggi; i > 0; i-- {
		for range i {
			fmt.Print("*")
		}
		fmt.Println()
	}
	
	return iTinggi
}