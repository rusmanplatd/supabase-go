package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/rusmanplatd/supabase-go"
	"github.com/rusmanplatd/supabase-go/pkg/auth"
	"github.com/rusmanplatd/supabase-go/pkg/postgrest"
)

// Types
type Product struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	Description   string    `json:"description"`
	Price         float64   `json:"price"`
	StockQuantity int       `json:"stock_quantity"`
	Category      string    `json:"category"`
	ImageURL      string    `json:"image_url"`
	CreatedAt     time.Time `json:"created_at"`
}

type CartItem struct {
	ID        string  `json:"id"`
	UserID    string  `json:"user_id"`
	ProductID string  `json:"product_id"`
	Quantity  int     `json:"quantity"`
	Product   Product `json:"product,omitempty" db:"-"` // Joined field
}

type Order struct {
	ID          string    `json:"id"`
	UserID      string    `json:"user_id"`
	Status      string    `json:"status"`
	TotalAmount float64   `json:"total_amount"`
	CreatedAt   time.Time `json:"created_at"`
}

type EcommerceService struct {
	client *supabase.Client
}

func NewEcommerceService(url, key string) (*EcommerceService, error) {
	client, err := supabase.NewClient(url, key, nil)
	if err != nil {
		return nil, err
	}
	return &EcommerceService{client: client}, nil
}

// Auth methods
func (s *EcommerceService) Register(email, password string) (*auth.User, error) {
	resp, err := s.client.Auth.SignUp(email, password, nil)
	if err != nil {
		return nil, err
	}
	return resp.User, nil
}

func (s *EcommerceService) Login(email, password string) (*auth.Session, error) {
	resp, err := s.client.Auth.SignInWithPassword(email, password)
	if err != nil {
		return nil, err
	}
	return resp.Session, nil
}

// Product methods
func (s *EcommerceService) ListProducts(ctx context.Context, page, pageSize int) ([]Product, error) {
	_, err := s.client.From("products").
		Select("*", nil).
		Range((page-1)*pageSize, page*pageSize-1).
		Order("created_at", &postgrest.OrderOptions{Ascending: false}).
		Execute()
	return nil, err
}

func (s *EcommerceService) SearchProducts(ctx context.Context, query string, minPrice, maxPrice float64) ([]Product, error) {
	qb := s.client.From("products").Select("*", nil)

	if query != "" {
		qb = qb.Ilike("name", fmt.Sprintf("%%%s%%", query))
	}
	if minPrice > 0 {
		qb = qb.Gte("price", fmt.Sprintf("%f", minPrice))
	}
	if maxPrice > 0 {
		qb = qb.Lte("price", fmt.Sprintf("%f", maxPrice))
	}

	_, err := qb.Execute()
	return nil, err
}

// Cart methods
func (s *EcommerceService) AddToCart(ctx context.Context, userID, productID string, quantity int) error {
	// Check if item exists
	_, err := s.client.From("cart_items").
		Select("*", nil).
		Eq("user_id", userID).
		Eq("product_id", productID).
		Execute()

	if err != nil {
		return err
	}

	// Simplified logic for example
	_, err = s.client.From("cart_items").
		Insert(map[string]interface{}{
			"user_id":    userID,
			"product_id": productID,
			"quantity":   quantity,
		}, nil).
		Execute()
	return err
}

func (s *EcommerceService) GetCart(ctx context.Context, userID string) ([]CartItem, error) {
	// Note: In a real app, you'd want to join with products table
	// Supabase-go supports this via Select("*, products(*)")
	_, err := s.client.From("cart_items").
		Select("*, products(*)", nil).
		Eq("user_id", userID).
		Execute()
	return nil, err
}

// Realtime
func (s *EcommerceService) SubscribeToStockUpdates(productID string) {
	channel := s.client.Channel("product_stock", nil)

	// Simplified realtime logic
	channel.Subscribe(nil, 0)
}

func main() {
	url := os.Getenv("SUPABASE_URL")
	key := os.Getenv("SUPABASE_KEY")

	if url == "" || key == "" {
		log.Fatal("SUPABASE_URL and SUPABASE_KEY are required")
	}

	svc, err := NewEcommerceService(url, key)
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	// Example usage flow
	fmt.Println("1. Listing products...")
	products, err := svc.ListProducts(ctx, 1, 10)
	if err != nil {
		log.Printf("Error listing products: %v", err)
	} else {
		fmt.Printf("Found %d products\n", len(products))
		for _, p := range products {
			fmt.Printf("- %s ($%.2f)\n", p.Name, p.Price)
		}
	}

	// Realtime subscription
	if len(products) > 0 {
		fmt.Println("\n2. Subscribing to stock updates...")
		svc.SubscribeToStockUpdates(products[0].ID)

		// Keep alive for demo
		// select {}
	}
}
