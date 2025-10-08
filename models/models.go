package models

type User struct {
    ID    string `json:"id"`
    Name  string `json:"name"`
    Email string `json:"email"`
}

type Product struct {
    ID          string  `json:"id"`
    Name        string  `json:"name"`
    Description string  `json:"description"`
    Price       float64 `json:"price"`
    Inventory   int     `json:"inventory"`
}

type Order struct {
    ID        string `json:"id"`
    UserID    string `json:"user_id"`
    ProductID string `json:"product_id"`
    Quantity  int    `json:"quantity"`
    Status    string `json:"status"`
}

type Payment struct {
    ID      string  `json:"id"`
    OrderID string  `json:"order_id"`
    Amount  float64 `json:"amount"`
    Status  string  `json:"status"`
}
