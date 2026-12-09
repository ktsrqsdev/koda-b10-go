package Channel

import "fmt"

type MessageStruct struct {
	Sender  string
	Message string
}

func SendMessage(ch chan<- MessageStruct, sender, message string) {
	ch <- MessageStruct{Sender: sender, Message: message}
}

func Whiteboard() {
	ch := make(chan MessageStruct)

	go func() {
		defer close(ch)
		SendMessage(ch, "Ayah", "Jangan lupa matikan lampu")
		SendMessage(ch, "Ibu", "Jangan lupa makan")
		SendMessage(ch, "Kakak", "gatau")
	}()

	no := 1
	for msg := range ch {
		fmt.Printf("%d. [%s]: %s\n", no, msg.Sender, msg.Message)
		no++
	}
}
