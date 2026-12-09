package whiteboard

import "fmt"

type Message struct {
	SenderName string
	Message    string
}

func (m Message) send(cmessage chan<- Message) {
	cmessage <- m
}

func NewMessage(senderName string, message string) Message {
	return Message{
		SenderName: senderName,
		Message:    message,
	}
}

func SendMessage(messages []Message, cmessage chan<- Message) {
	defer close(cmessage)
	for _, msg := range messages {
		msg.send(cmessage)
	}
}

func WhiteBoard(cmessage <-chan Message) {
	fmt.Println("White board show")
	for msg := range cmessage {
		fmt.Printf("Sender: %s, Message: %s\n", msg.SenderName, msg.Message)
	}
}
