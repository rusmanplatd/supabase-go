# E-Commerce Platform Example

A complete e-commerce backend built with Supabase Go client demonstrating:

- Product catalog management
- Shopping cart with realtime updates
- Order processing
- User authentication and profiles
- Inventory tracking
- Product search and filtering

## Database Schema

```sql
-- Products table
CREATE TABLE products (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    description TEXT,
    price DECIMAL(10,2) NOT NULL,
    stock_quantity INTEGER DEFAULT 0,
    category TEXT,
    image_url TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- Cart items table
CREATE TABLE cart_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL,
    product_id UUID REFERENCES products(id) ON DELETE CASCADE,
    quantity INTEGER DEFAULT 1,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Orders table
CREATE TABLE orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL,
    status TEXT DEFAULT 'pending',
    total_amount DECIMAL(10,2) NOT NULL,
    shipping_address JSONB,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- Order items table
CREATE TABLE order_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id UUID REFERENCES orders(id) ON DELETE CASCADE,
    product_id UUID REFERENCES products(id),
    quantity INTEGER NOT NULL,
    price_at_purchase DECIMAL(10,2) NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Enable RLS
ALTER TABLE products ENABLE ROW LEVEL SECURITY;
ALTER TABLE cart_items ENABLE ROW LEVEL SECURITY;
ALTER TABLE orders ENABLE ROW LEVEL SECURITY;
ALTER TABLE order_items ENABLE ROW LEVEL SECURITY;

-- Policies
CREATE POLICY "Products are viewable by everyone" ON products FOR SELECT USING (true);
CREATE POLICY "Cart items are viewableonly by owner" ON cart_items FOR SELECT USING (auth.uid() = user_id);
CREATE POLICY "Orders are viewable only by owner" ON orders FOR SELECT USING (auth.uid() = user_id);
```

## Features Demonstrated

### 1. Product Catalog

- Browse products with pagination
- Search products by name/category
- Filter by price range
- Real-time stock level updates

### 2. Shopping Cart

- Add/remove items
- Update quantities
- Real-time cart synchronization across devices
- Cart persistence

### 3. Order Management

- Create orders from cart
- Order status tracking
- Order history
- Inventory deduction

### 4. User Management

- Authentication
- User profiles
- Order history
- Saved addresses

## Running the Example

```bash
# Set environment variables
export SUPABASE_URL=https://your-project.supabase.co
export SUPABASE_KEY=your-anon-key

# Run the application
go run main.go
```

## API Endpoints (if using as HTTP service)

```
POST   /auth/register          - Register new user
POST   /auth/login             - Login user
GET    /products               - List products
GET    /products/:id           - Get product details
GET    /products/search        - Search products
POST   /cart/add               - Add to cart
DELETE /cart/remove/:id        - Remove from cart
GET    /cart                   - Get cart items
POST   /orders                 - Create order
GET    /orders                 - Get user orders
GET    /orders/:id             - Get order details
```

## Code Highlights

### Product Search with Filters

```go
func (s *EcommerceService) SearchProducts(ctx context.Context, query string, category string, minPrice, maxPrice float64) ([]Product, error) {
    var products []Product
    
    qb := s.client.From("products").
        Select("*")
    
    if query != "" {
        qb = qb.Ilike("name", fmt.Sprintf("%%%s%%", query))
    }
    
    if category != "" {
        qb = qb.Eq("category", category)
    }
    
    if minPrice > 0 {
        qb = qb.Gte("price", minPrice)
    }
    
    if maxPrice > 0 {
        qb = qb.Lte("price", maxPrice)
    }
    
    _, err := qb.ExecuteWithContext(ctx, &products)
    return products, err
}
```

### Real-time Cart Updates

```go
func (s *EcommerceService) SubscribeToCart(userID string, callback func(CartItem)) {
    channel := s.client.Channel(fmt.Sprintf("cart:%s", userID), nil)
    
    channel.On("INSERT", func(payload supabase.Payload) {
        // Handle new cart item
        var item CartItem
        // Parse payload into item
        callback(item)
    })
    
    channel.On("UPDATE", func(payload supabase.Payload) {
        // Handle cart item update
    })
    
    channel.On("DELETE", func(payload supabase.Payload) {
        // Handle cart item removal
    })
    
    channel.Subscribe()
}
```

### Order Creation with Inventory Management

```go
func (s *EcommerceService) CreateOrder(ctx context.Context, userID string) (*Order, error) {
    // 1. Get cart items
    cartItems, err := s.GetCartItems(ctx, userID)
    if err != nil {
        return nil, err
    }
    
    // 2. Calculate total
    var total float64
    for _, item := range cartItems {
        total += item.Product.Price * float64(item.Quantity)
    }
    
    // 3. Create order
    order := &Order{
        UserID:      userID,
        Status:      "pending",
        TotalAmount: total,
    }
    
    var orders []Order
    _, err = s.client.From("orders").
        Insert(order).
        ExecuteWithContext(ctx, &orders)
    if err != nil {
        return nil, err
    }
    
    createdOrder := &orders[0]
    
    // 4. Create order items and update inventory
    for _, cartItem := range cartItems {
        orderItem := &OrderItem{
            OrderID:         createdOrder.ID,
            ProductID:       cartItem.ProductID,
            Quantity:        cartItem.Quantity,
            PriceAtPurchase: cartItem.Product.Price,
        }
        
        _, err = s.client.From("order_items").
            Insert(orderItem).
            ExecuteWithContext(ctx, nil)
        if err != nil {
            return nil, err
        }
        
        // Update inventory
        _, err = s.client.Rpc("decrease_stock", map[string]interface{}{
            "product_id": cartItem.ProductID,
            "amount":     cartItem.Quantity,
        }, nil)
        if err != nil {
            return nil, err
        }
    }
    
    // 5. Clear cart
    _, err = s.client.From("cart_items").
        Delete().
        Eq("user_id", userID).
        ExecuteWithContext(ctx, nil)
    
    return createdOrder, nil
}
```

## Testing

```bash
# Run tests
go test ./...

# Run with coverage
go test -cover ./...
```

## Performance Considerations

1. **Indexing**: Add indexes on frequently queried columns
2. **Caching**: Cache product catalog
3. **Pagination**: Always paginate product lists
4. **Connection Pooling**: Reuse Supabase client
5. **Batch Operations**: Use bulk inserts for order items

## Security

1. **RLS Policies**: Ensure proper row-level security
2. **Input Validation**: Validate all user inputs
3. **Rate Limiting**: Implement rate limiting for API endpoints
4. **SQL Injection**: Use parameterized queries (handled by client)

## Future Enhancements

- Product recommendations
- Inventory alerts (realtime)
- Payment integration
- Shipping calculation
- Coupon/discount system
- Product reviews and ratings
- Wishlist functionality
- Email notifications
