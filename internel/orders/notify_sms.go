package orders

import "fmt"

type SMSSender struct{}

func (s SMSSender) Send(to string, messege string) error {
    fmt.Printf("SMS -> %s: %s\n", to, messege)
    return nil
}
