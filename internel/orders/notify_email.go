package orders

import "fmt"

type EmailSender struct{}

func (e EmailSender) Send(to string, messege string) error {
    fmt.Printf("Email -> %s: %s\n", to, messege)
    return nil
}
