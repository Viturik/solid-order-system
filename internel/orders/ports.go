package orders

// инициализация хранилища ISP
type RepositoryInitializer interface {
    Init() error
}

// запись заказа ISP
type RepositoryWriter interface {
    Create(order Order) error
}

// отправка уведомлений
type Notifier interface {
    Send(to string, messagr string) error
}
