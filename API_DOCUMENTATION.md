# Agritech API Documentation

**Base URL:** `http://localhost:3000/api/v1`

**Authentication:** Bearer Token (JWT)

---

## Table of Contents

1. [Authentication](#1-authentication)
2. [Addresses](#2-addresses)
3. [Wallet & Payment](#3-wallet--payment)
4. [Products](#4-products)
5. [Cart](#5-cart)
6. [Shipping Estimates](#6-shipping-estimates)
7. [Orders & Checkout](#7-orders--checkout)
8. [Vehicles (Public)](#8-vehicles-public)
9. [Driver Routes (Marketplace)](#9-driver-routes-marketplace)
10. [Shipping Requests (Marketplace)](#10-shipping-requests-marketplace)
11. [Common Data Types](#11-common-data-types)
12. [Error Responses](#12-error-responses)

---

## 1. Authentication

### 1.1 Register

**Endpoint:** `POST /register`

**Description:** Register a new user (buyer, driver, or petani/seller)

**Authentication:** None

**Request Body:**
```json
{
  "name": "string",           // Required, user's full name
  "email": "string",          // Required, unique email
  "password": "string",       // Required, min 6 characters
  "phone_number": "string",   // Required, phone number
  "role": "string"            // Required, enum: "buyer", "driver", "petani"
}
```

**Success Response:** `201 Created`
```json
{
  "success": true,
  "message": "User registered successfully",
  "data": {
    "id": "uuid",
    "name": "string",
    "email": "string",
    "phone_number": "string",
    "role": "string",
    "token": "jwt_token_string",
    "created_at": "2025-12-26T00:00:00Z"
  }
}
```

**Example:**
```bash
curl -X POST http://localhost:3000/api/v1/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Buyer",
    "email": "buyer@test.com",
    "password": "password123",
    "phone_number": "081234567890",
    "role": "buyer"
  }'
```

**Error Responses:**
- `400 Bad Request` - Invalid input or email already exists
- `500 Internal Server Error` - Server error

---

### 1.2 Login

**Endpoint:** `POST /login`

**Description:** Login with email and password

**Authentication:** None

**Request Body:**
```json
{
  "email": "string",         // Required
  "password": "string"       // Required
}
```

**Success Response:** `200 OK`
```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "id": "uuid",
    "name": "string",
    "email": "string",
    "phone_number": "string",
    "role": "string",
    "token": "jwt_token_string"
  }
}
```

**Example:**
```bash
curl -X POST http://localhost:3000/api/v1/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "buyer@test.com",
    "password": "password123"
  }'
```

**Error Responses:**
- `401 Unauthorized` - Invalid credentials
- `400 Bad Request` - Missing fields

---

## 2. Addresses

### 2.1 Create Address

**Endpoint:** `POST /addresses`

**Description:** Create a new address for the authenticated user

**Authentication:** Required (Bearer Token)

**Request Body:**
```json
{
  "label": "string",               // Required, e.g., "Home", "Office"
  "full_address": "string",        // Required, complete address
  "city": "string",                // Required
  "district": "string",            // Required
  "province": "string",            // Required
  "postal_code": "string",         // Required
  "latitude": "float64",           // Required, GPS coordinate
  "longitude": "float64",          // Required, GPS coordinate
  "is_default": "boolean"          // Optional, default: false
}
```

**Success Response:** `201 Created`
```json
{
  "success": true,
  "message": "Address created successfully",
  "data": {
    "id": 1,
    "user_id": "uuid",
    "label": "Home",
    "full_address": "Jl. Sudirman No. 123, Jakarta Pusat",
    "city": "Jakarta",
    "district": "Tanah Abang",
    "province": "DKI Jakarta",
    "postal_code": "10270",
    "latitude": -6.2088,
    "longitude": 106.8456,
    "is_default": true,
    "created_at": "2025-12-26T00:00:00Z",
    "updated_at": "2025-12-26T00:00:00Z"
  }
}
```

---

### 2.2 Get My Addresses

**Endpoint:** `GET /addresses`

**Description:** Get all addresses for the authenticated user

**Authentication:** Required (Bearer Token)

**Success Response:** `200 OK`
```json
{
  "success": true,
  "data": [
    {
      "id": 1,
      "user_id": "uuid",
      "label": "Home",
      "full_address": "Jl. Sudirman No. 123, Jakarta Pusat",
      "city": "Jakarta",
      "district": "Tanah Abang",
      "province": "DKI Jakarta",
      "postal_code": "10270",
      "latitude": -6.2088,
      "longitude": 106.8456,
      "is_default": true,
      "created_at": "2025-12-26T00:00:00Z",
      "updated_at": "2025-12-26T00:00:00Z"
    }
  ]
}
```

---

### 2.3 Get Address by ID

**Endpoint:** `GET /addresses/:id`

**Description:** Get a specific address by ID

**Authentication:** Required (Bearer Token)

**Path Parameters:**
- `id` (integer) - Address ID

**Success Response:** `200 OK`
```json
{
  "success": true,
  "data": {
    "id": 1,
    "user_id": "uuid",
    "label": "Home",
    "full_address": "Jl. Sudirman No. 123, Jakarta Pusat",
    "city": "Jakarta",
    "district": "Tanah Abang",
    "province": "DKI Jakarta",
    "postal_code": "10270",
    "latitude": -6.2088,
    "longitude": 106.8456,
    "is_default": true,
    "created_at": "2025-12-26T00:00:00Z",
    "updated_at": "2025-12-26T00:00:00Z"
  }
}
```

---

### 2.4 Update Address

**Endpoint:** `PUT /addresses/:id`

**Description:** Update an existing address

**Authentication:** Required (Bearer Token)

**Request Body:** (All fields optional, only send what needs to be updated)
```json
{
  "label": "string",
  "full_address": "string",
  "city": "string",
  "district": "string",
  "province": "string",
  "postal_code": "string",
  "latitude": "float64",
  "longitude": "float64",
  "is_default": "boolean"
}
```

**Success Response:** `200 OK`
```json
{
  "success": true,
  "message": "Address updated successfully",
  "data": {
    "id": 1,
    "user_id": "uuid",
    "label": "Office",
    "full_address": "Jl. Gatot Subroto No. 456",
    // ... other fields
  }
}
```

---

### 2.5 Set Default Address

**Endpoint:** `POST /addresses/:id/set-default`

**Description:** Set an address as the default address (unsets other defaults)

**Authentication:** Required (Bearer Token)

**Success Response:** `200 OK`
```json
{
  "success": true,
  "message": "Default address updated"
}
```

---

### 2.6 Delete Address

**Endpoint:** `DELETE /addresses/:id`

**Description:** Delete an address

**Authentication:** Required (Bearer Token)

**Success Response:** `200 OK`
```json
{
  "success": true,
  "message": "Address deleted successfully"
}
```

---

## 3. Wallet & Payment

### 3.1 Get Wallet Balance

**Endpoint:** `GET /wallet`

**Description:** Get wallet balance. Auto-creates wallet if not exists.

**Authentication:** Required (Bearer Token)

**Success Response:** `200 OK`
```json
{
  "success": true,
  "data": {
    "id": "uuid",
    "user_id": "uuid",
    "balance": 500000.00,
    "updated_at": "2025-12-26T00:00:00Z"
  }
}
```

---

### 3.2 Top Up Wallet

**Endpoint:** `POST /wallet/topup`

**Description:** Add balance to wallet

**Authentication:** Required (Bearer Token)

**Request Body:**
```json
{
  "amount": "float64"     // Required, must be > 0
}
```

**Success Response:** `200 OK`
```json
{
  "success": true,
  "message": "Top up successful",
  "data": {
    "transaction_id": "uuid",
    "wallet_id": "uuid",
    "type": "TOPUP",
    "amount": 500000.00,
    "new_balance": 500000.00,
    "created_at": "2025-12-26T00:00:00Z"
  }
}
```

---

### 3.3 Get Transaction History

**Endpoint:** `GET /wallet/transactions`

**Description:** Get wallet transaction history with pagination

**Authentication:** Required (Bearer Token)

**Query Parameters:**
- `page` (integer, optional) - Page number, default: 1
- `limit` (integer, optional) - Items per page, default: 20, max: 100

**Success Response:** `200 OK`
```json
{
  "success": true,
  "data": {
    "transactions": [
      {
        "id": "uuid",
        "wallet_id": "uuid",
        "type": "TOPUP",           // TOPUP, PAYMENT, INCOME, WITHDRAWAL, REFUND
        "amount": 500000.00,
        "reference": "Top up via...",
        "created_at": "2025-12-26T00:00:00Z"
      }
    ],
    "pagination": {
      "page": 1,
      "limit": 20,
      "total": 45,
      "total_pages": 3
    }
  }
}
```

**Transaction Types:**
- `TOPUP` - User adds money to wallet
- `PAYMENT` - User pays for order
- `INCOME` - Driver/seller receives payment
- `WITHDRAWAL` - User withdraws money
- `REFUND` - Refund from cancelled order

---

### 3.4 Pay Order with Wallet

**Endpoint:** `POST /orders/:order_id/pay`

**Description:** Pay for an order using wallet balance

**Authentication:** Required (Bearer Token)

**Path Parameters:**
- `order_id` (uuid) - Order ID to pay

**Success Response:** `200 OK`
```json
{
  "success": true,
  "message": "Payment successful",
  "data": {
    "order_id": "uuid",
    "amount_paid": 350000.00,
    "new_balance": 150000.00,
    "payment_time": "2025-12-26T00:00:00Z"
  }
}
```

**Error Responses:**
- `400 Bad Request` - Insufficient balance
- `404 Not Found` - Order not found
- `409 Conflict` - Order already paid

---

## 4. Products

### 4.1 List Products

**Endpoint:** `GET /products`

**Description:** Get list of all products (public endpoint)

**Authentication:** None

**Query Parameters:**
- `page` (integer, optional) - Page number, default: 1
- `limit` (integer, optional) - Items per page, default: 20

**Success Response:** `200 OK`
```json
{
  "success": true,
  "data": {
    "products": [
      {
        "id": 1,
        "seller_id": "uuid",
        "seller": {
          "id": "uuid",
          "name": "Pak Tani",
          "email": "petani@test.com",
          "phone_number": "081234567892",
          "role": "petani"
        },
        "name": "Kentang Dieng Premium",
        "description": "Kentang segar dari pegunungan Dieng",
        "price_per_kg": 15000.00,
        "available_qty": 100.00,
        "origin_address_id": 1,
        "origin_address": {
          "id": 1,
          "full_address": "Desa Dieng, Wonosobo",
          "latitude": -7.2,
          "longitude": 109.9
        },
        "created_at": "2025-12-26T00:00:00Z",
        "updated_at": "2025-12-26T00:00:00Z"
      }
    ],
    "pagination": {
      "page": 1,
      "limit": 20,
      "total": 50,
      "total_pages": 3
    }
  }
}
```

---

### 4.2 Get Product Detail

**Endpoint:** `GET /products/:id`

**Description:** Get detailed information about a product

**Authentication:** None

**Path Parameters:**
- `id` (integer) - Product ID

**Success Response:** `200 OK`
```json
{
  "success": true,
  "data": {
    "id": 1,
    "seller_id": "uuid",
    "seller": {
      "id": "uuid",
      "name": "Pak Tani",
      "email": "petani@test.com",
      "phone_number": "081234567892",
      "role": "petani"
    },
    "name": "Kentang Dieng Premium",
    "description": "Kentang segar dari pegunungan Dieng",
    "price_per_kg": 15000.00,
    "available_qty": 100.00,
    "origin_address": {
      "id": 1,
      "full_address": "Desa Dieng, Wonosobo",
      "city": "Wonosobo",
      "province": "Jawa Tengah",
      "latitude": -7.2,
      "longitude": 109.9
    },
    "created_at": "2025-12-26T00:00:00Z",
    "updated_at": "2025-12-26T00:00:00Z"
  }
}
```

---

### 4.3 Create Product (Petani Only)

**Endpoint:** `POST /products`

**Description:** Create a new product (only for users with role "petani")

**Authentication:** Required (Bearer Token, role: petani)

**Request Body:**
```json
{
  "name": "string",                    // Required
  "description": "string",             // Required
  "price_per_kg": "float64",           // Required, must be > 0
  "available_qty": "float64",          // Required, must be >= 0
  "origin_address_id": "integer"       // Optional, product origin location
}
```

**Success Response:** `201 Created`
```json
{
  "success": true,
  "message": "Product created successfully",
  "data": {
    "id": 1,
    "seller_id": "uuid",
    "name": "Kentang Dieng Premium",
    "description": "Kentang segar dari pegunungan Dieng",
    "price_per_kg": 15000.00,
    "available_qty": 100.00,
    "created_at": "2025-12-26T00:00:00Z"
  }
}
```

**Error Responses:**
- `403 Forbidden` - User is not a petani
- `400 Bad Request` - Invalid input

---

## 5. Cart

### 5.1 Get My Cart

**Endpoint:** `GET /cart`

**Description:** Get current user's shopping cart. Auto-creates cart if not exists.

**Authentication:** Required (Bearer Token)

**Success Response:** `200 OK`
```json
{
  "success": true,
  "data": {
    "id": "uuid",
    "user_id": "uuid",
    "items": [
      {
        "id": 1,
        "cart_id": "uuid",
        "product_id": 1,
        "product": {
          "id": 1,
          "name": "Kentang Dieng Premium",
          "price_per_kg": 15000.00,
          "available_qty": 100.00,
          "seller_id": "uuid"
        },
        "quantity": 10.00
      }
    ],
    "total_items": 1,
    "total_weight": 10.00,
    "subtotal": 150000.00,
    "updated_at": "2025-12-26T00:00:00Z"
  }
}
```

---

### 5.2 Add Item to Cart

**Endpoint:** `POST /cart/items`

**Description:** Add a product to cart or update quantity if already exists

**Authentication:** Required (Bearer Token)

**Request Body:**
```json
{
  "product_id": "integer",    // Required
  "quantity": "float64"       // Required, must be > 0
}
```

**Success Response:** `201 Created`
```json
{
  "success": true,
  "message": "Item added to cart",
  "data": {
    "id": 1,
    "cart_id": "uuid",
    "product_id": 1,
    "product": {
      "id": 1,
      "name": "Kentang Dieng Premium",
      "price_per_kg": 15000.00
    },
    "quantity": 10.00
  }
}
```

**Error Responses:**
- `404 Not Found` - Product not found
- `400 Bad Request` - Insufficient stock

---

### 5.3 Update Cart Item

**Endpoint:** `PUT /cart/items/:item_id`

**Description:** Update quantity of a cart item

**Authentication:** Required (Bearer Token)

**Path Parameters:**
- `item_id` (integer) - Cart item ID

**Request Body:**
```json
{
  "quantity": "float64"    // Required, must be > 0
}
```

**Success Response:** `200 OK`
```json
{
  "success": true,
  "message": "Cart item updated",
  "data": {
    "id": 1,
    "product_id": 1,
    "quantity": 15.00
  }
}
```

---

### 5.4 Remove Cart Item

**Endpoint:** `DELETE /cart/items/:item_id`

**Description:** Remove a specific item from cart

**Authentication:** Required (Bearer Token)

**Success Response:** `200 OK`
```json
{
  "success": true,
  "message": "Item removed from cart"
}
```

---

### 5.5 Clear Cart

**Endpoint:** `DELETE /cart`

**Description:** Remove all items from cart

**Authentication:** Required (Bearer Token)

**Success Response:** `200 OK`
```json
{
  "success": true,
  "message": "Cart cleared"
}
```

---

## 6. Shipping Estimates

### 6.1 Estimate by Coordinates

**Endpoint:** `POST /shipping/estimate`

**Description:** Calculate shipping cost using GPS coordinates

**Authentication:** None

**Request Body:**
```json
{
  "origin_lat": "float64",       // Required, pickup latitude
  "origin_lon": "float64",       // Required, pickup longitude
  "dest_lat": "float64",         // Required, destination latitude
  "dest_lon": "float64",         // Required, destination longitude
  "weight": "float64",           // Required, weight in kg
  "delivery_date": "string"      // Required, format: "YYYY-MM-DD"
}
```

**Success Response:** `200 OK`
```json
{
  "success": true,
  "data": {
    "distance_km": 450.5,
    "estimates": [
      {
        "vehicle_type": "MOTOR",
        "vehicle_name": "Motor",
        "max_capacity_kg": 50.0,
        "can_fit": false,
        "base_fare": 15000.00,
        "distance_cost": 450500.00,
        "weight_cost": 60000.00,
        "total_cost": 525500.00,
        "estimated_duration": "8-10 hours"
      },
      {
        "vehicle_type": "PICKUP",
        "vehicle_name": "Pickup",
        "max_capacity_kg": 500.0,
        "can_fit": true,
        "base_fare": 30000.00,
        "distance_cost": 675750.00,
        "weight_cost": 45000.00,
        "total_cost": 750750.00,
        "estimated_duration": "6-8 hours"
      },
      {
        "vehicle_type": "TRUCK",
        "vehicle_name": "Truck",
        "max_capacity_kg": 2000.0,
        "can_fit": true,
        "base_fare": 50000.00,
        "distance_cost": 901000.00,
        "weight_cost": 30000.00,
        "total_cost": 981000.00,
        "estimated_duration": "6-8 hours"
      }
    ]
  }
}
```

---

### 6.2 Estimate by Address IDs

**Endpoint:** `POST /shipping/estimate-by-address`

**Description:** Calculate shipping cost using saved addresses

**Authentication:** None (but addresses must exist)

**Request Body:**
```json
{
  "origin_address_id": "integer",       // Required
  "destination_address_id": "integer",  // Required
  "weight": "float64",                  // Required, weight in kg
  "delivery_date": "string"             // Required, format: "YYYY-MM-DD"
}
```

**Success Response:** `200 OK` (same format as 6.1)

---

### 6.3 Quick Estimate by Product

**Endpoint:** `POST /shipping/estimate-by-product`

**Description:** Get total price (product + shipping) for a quick checkout

**Authentication:** None

**Request Body:**
```json
{
  "product_id": "integer",              // Required
  "destination_address_id": "integer",  // Required
  "quantity": "float64",                // Required, quantity in kg
  "delivery_date": "string"             // Required, format: "YYYY-MM-DD"
}
```

**Success Response:** `200 OK`
```json
{
  "success": true,
  "data": {
    "product": {
      "id": 1,
      "name": "Kentang Dieng Premium",
      "price_per_kg": 15000.00
    },
    "quantity_kg": 30.0,
    "product_total": 450000.00,
    "distance_km": 450.5,
    "shipping_estimates": [
      {
        "vehicle_type": "PICKUP",
        "shipping_cost": 750750.00,
        "grand_total": 1200750.00
      }
    ]
  }
}
```

---

## 7. Orders & Checkout

### 7.1 Checkout

**Endpoint:** `POST /checkout`

**Description:** Create order from cart or direct items

**Authentication:** Required (Bearer Token)

**Request Body:**
```json
{
  "items": [                          // Required if not using cart
    {
      "product_id": "integer",
      "quantity": "float64"
    }
  ],
  "delivery_address_id": "integer",   // Required
  "expected_delivery": "string",      // Required, format: "YYYY-MM-DD"
  "service_type": "string"            // Optional, "SOLO" or "POOL", default: "POOL"
}
```

**Success Response:** `200 OK`
```json
{
  "success": true,
  "message": "Order created successfully",
  "data": {
    "order_id": "uuid",
    "status": "WAITING_PAYMENT",
    "service_type": "POOL",
    "items": [
      {
        "product_id": 1,
        "product_name": "Kentang Dieng Premium",
        "quantity": 30.0,
        "price": 15000.00,
        "subtotal": 450000.00
      }
    ],
    "pickup_address": {
      "full_address": "Desa Dieng, Wonosobo",
      "latitude": -7.2,
      "longitude": 109.9
    },
    "delivery_address": {
      "full_address": "Jl. Sudirman No. 123, Jakarta Pusat",
      "latitude": -6.2088,
      "longitude": 106.8456
    },
    "total_weight": 30.0,
    "items_total": 450000.00,
    "shipping_cost": 750750.00,
    "app_fee": 25000.00,
    "grand_total": 1225750.00,
    "expected_delivery_at": "2025-12-29T00:00:00Z",
    "pool_cutoff_at": "2025-12-28T00:00:00Z",
    "created_at": "2025-12-26T00:00:00Z"
  }
}
```

**Order Statuses:**
- `DRAFT` - User still in cart
- `WAITING_POOL` - Looking for pool partners
- `POOL_CONFIRMED` - Pool formed, ready to pay
- `POOL_TIMEOUT_SOLO` - Pool timeout, upgraded to solo
- `WAITING_PAYMENT` - Awaiting payment
- `PAID_WAITING_HARVEST` - Paid, waiting for harvest
- `READY_TO_PICKUP` - Ready for pickup
- `DRIVER_ASSIGNED` - Driver assigned
- `IN_TRANSIT` - In delivery
- `DELIVERED` - Delivered to buyer
- `COMPLETED` - Transaction completed
- `DISPUTE` - Under dispute
- `CANCELLED` - Order cancelled

---

### 7.2 Get Order Status

**Endpoint:** `GET /orders/:order_id/status`

**Description:** Get current status and details of an order

**Authentication:** Required (Bearer Token)

**Success Response:** `200 OK`
```json
{
  "success": true,
  "data": {
    "order_id": "uuid",
    "status": "IN_TRANSIT",
    "service_type": "POOL",
    "tracking_info": {
      "driver": {
        "name": "Driver John",
        "phone_number": "081234567891",
        "vehicle_type": "PICKUP",
        "vehicle_no": "B 1234 XYZ"
      },
      "current_location": {
        "latitude": -6.5,
        "longitude": 106.5,
        "updated_at": "2025-12-26T10:30:00Z"
      },
      "estimated_arrival": "2025-12-26T18:00:00Z"
    },
    "timeline": [
      {
        "status": "WAITING_PAYMENT",
        "timestamp": "2025-12-26T00:00:00Z"
      },
      {
        "status": "PAID_WAITING_HARVEST",
        "timestamp": "2025-12-26T01:00:00Z"
      },
      {
        "status": "IN_TRANSIT",
        "timestamp": "2025-12-26T08:00:00Z"
      }
    ]
  }
}
```

---

## 8. Vehicles (Public)

### 8.1 Get Vehicles

**Endpoint:** `GET /vehicles`

**Description:** Get list of available vehicle types with capacity and pricing

**Authentication:** None

**Success Response:** `200 OK`
```json
{
  "success": true,
  "data": [
    {
      "code": "MOTOR",
      "name": "Motor",
      "max_capacity": 50.0,
      "base_fare": 15000.00,
      "rate_per_km": 1000.00,
      "rate_per_kg": 2000.00
    },
    {
      "code": "PICKUP",
      "name": "Pickup",
      "max_capacity": 500.0,
      "base_fare": 30000.00,
      "rate_per_km": 1500.00,
      "rate_per_kg": 1500.00
    },
    {
      "code": "TRUCK",
      "name": "Truck",
      "max_capacity": 2000.0,
      "base_fare": 50000.00,
      "rate_per_km": 2000.00,
      "rate_per_kg": 1000.00
    }
  ]
}
```

**Pricing Formula:**
```
total_cost = base_fare + (distance_km * rate_per_km) + (weight_kg * rate_per_kg)
```

---

## 9. Driver Routes (Marketplace)

### 9.1 Register Route

**Endpoint:** `POST /driver/routes`

**Description:** Driver posts an available route with vehicle capacity

**Authentication:** Required (Bearer Token, role: driver)

**Request Body:**
```json
{
  "vehicle_type": "string",           // Required, enum: "MOTOR", "PICKUP", "TRUCK"
  "origin_lat": "float64",            // Required
  "origin_long": "float64",           // Required
  "origin_address": "string",         // Required
  "dest_lat": "float64",              // Required
  "dest_long": "float64",             // Required
  "dest_address": "string",           // Required
  "departure_time": "string",         // Required, format: "YYYY-MM-DD HH:MM"
  "estimated_arrival": "string",      // Required, format: "YYYY-MM-DD HH:MM"
  "min_price_per_kg": "float64"       // Required, minimum price driver accepts per kg
}
```

**Success Response:** `201 Created`
```json
{
  "success": true,
  "message": "Route registered successfully",
  "data": {
    "id": "uuid",
    "driver_id": "uuid",
    "driver": {
      "name": "Driver John",
      "phone_number": "081234567891"
    },
    "vehicle_type": "PICKUP",
    "max_capacity_kg": 500.0,
    "current_load_kg": 0.0,
    "available_kg": 500.0,
    "origin_lat": -7.5,
    "origin_long": 110.0,
    "origin_address": "Wonosobo, Jawa Tengah",
    "dest_lat": -6.2,
    "dest_long": 106.8,
    "dest_address": "Jakarta Pusat",
    "departure_time": "2025-12-26T08:00:00Z",
    "estimated_arrival": "2025-12-26T18:00:00Z",
    "min_price_per_kg": 2000.00,
    "status": "AVAILABLE",
    "created_at": "2025-12-26T00:00:00Z"
  }
}
```

**Route Statuses:**
- `DRAFT` - Not yet published
- `AVAILABLE` - Open for requests
- `IN_TRANSIT` - Currently in delivery
- `COMPLETED` - Route completed
- `CANCELLED` - Route cancelled

---

### 9.2 Get My Routes

**Endpoint:** `GET /driver/routes`

**Description:** Get all routes created by the authenticated driver

**Authentication:** Required (Bearer Token, role: driver)

**Success Response:** `200 OK`
```json
{
  "success": true,
  "data": [
    {
      "id": "uuid",
      "vehicle_type": "PICKUP",
      "max_capacity_kg": 500.0,
      "current_load_kg": 150.0,
      "available_kg": 350.0,
      "origin_address": "Wonosobo, Jawa Tengah",
      "dest_address": "Jakarta Pusat",
      "departure_time": "2025-12-26T08:00:00Z",
      "status": "AVAILABLE",
      "assignments_count": 3,
      "total_earnings": 300000.00
    }
  ]
}
```

---

### 9.3 Get Route Details

**Endpoint:** `GET /driver/routes/:route_id`

**Description:** Get detailed information about a specific route

**Authentication:** Required (Bearer Token, role: driver)

**Success Response:** `200 OK`
```json
{
  "success": true,
  "data": {
    "id": "uuid",
    "driver_id": "uuid",
    "vehicle_type": "PICKUP",
    "max_capacity_kg": 500.0,
    "current_load_kg": 150.0,
    "available_kg": 350.0,
    "origin_lat": -7.5,
    "origin_long": 110.0,
    "origin_address": "Wonosobo, Jawa Tengah",
    "dest_lat": -6.2,
    "dest_long": 106.8,
    "dest_address": "Jakarta Pusat",
    "departure_time": "2025-12-26T08:00:00Z",
    "estimated_arrival": "2025-12-26T18:00:00Z",
    "min_price_per_kg": 2000.00,
    "status": "AVAILABLE",
    "assignments": [
      {
        "id": 1,
        "shipping_request_id": "uuid",
        "sequence_number": 1,
        "allocated_weight": 50.0,
        "agreed_price": 100000.00,
        "status": "CONFIRMED",
        "pickup_address": "Desa Dieng, Wonosobo",
        "dest_address": "Jakarta Selatan"
      }
    ],
    "created_at": "2025-12-26T00:00:00Z"
  }
}
```

---

### 9.4 Find Matching Requests

**Endpoint:** `GET /driver/routes/:route_id/available-requests`

**Description:** Get shipping requests that match this route (smart matching algorithm)

**Authentication:** Required (Bearer Token, role: driver)

**Success Response:** `200 OK`
```json
{
  "success": true,
  "data": {
    "route_id": "uuid",
    "available_capacity": 350.0,
    "matching_requests": [
      {
        "request_id": "uuid",
        "user": {
          "name": "John Buyer",
          "phone_number": "081234567890"
        },
        "pickup_lat": -7.5,
        "pickup_long": 110.0,
        "pickup_address": "Desa Dieng, Wonosobo",
        "dest_lat": -6.2,
        "dest_long": 106.8,
        "dest_address": "Jakarta Pusat",
        "weight_kg": 50.0,
        "max_budget": 150000.00,
        "pickup_time_start": "2025-12-26T08:00:00Z",
        "pickup_time_end": "2025-12-26T12:00:00Z",
        "expected_delivery": "2025-12-27T15:00:00Z",
        "match_score": 95,
        "estimated_price": 100000.00,
        "deviation_km": 5.2,
        "fits_capacity": true,
        "fits_schedule": true
      }
    ]
  }
}
```

**Match Score Calculation (0-100):**
- Route deviation: Lower deviation = higher score
- Budget compatibility: Price within budget = bonus points
- Schedule compatibility: Fits time window = bonus points
- Capacity fit: Weight fits available capacity

---

### 9.5 Accept Shipping Request

**Endpoint:** `POST /driver/routes/:route_id/accept-request/:request_id`

**Description:** Driver accepts a buyer's shipping request

**Authentication:** Required (Bearer Token, role: driver)

**Success Response:** `200 OK`
```json
{
  "success": true,
  "message": "Shipping request accepted",
  "data": {
    "assignment_id": 1,
    "route_id": "uuid",
    "request_id": "uuid",
    "sequence_number": 1,
    "allocated_weight": 50.0,
    "agreed_price": 100000.00,
    "status": "CONFIRMED",
    "pickup_time": "2025-12-26T08:00:00Z",
    "route_updated": {
      "current_load_kg": 200.0,
      "available_kg": 300.0
    }
  }
}
```

**System Actions:**
1. Creates RouteAssignment
2. Updates route capacity (current_load += request weight)
3. Updates request status to ACCEPTED
4. Calculates agreed price based on weight and min_price_per_kg

**Error Responses:**
- `400 Bad Request` - Insufficient capacity or schedule conflict
- `409 Conflict` - Request already accepted by another driver

---

### 9.6 Update Route

**Endpoint:** `PUT /driver/routes/:route_id`

**Description:** Update route details (only if no active assignments)

**Authentication:** Required (Bearer Token, role: driver)

**Request Body:** (All fields optional)
```json
{
  "min_price_per_kg": "float64",
  "departure_time": "string",
  "estimated_arrival": "string"
}
```

**Success Response:** `200 OK`
```json
{
  "success": true,
  "message": "Route updated successfully",
  "data": {
    "id": "uuid",
    "min_price_per_kg": 2500.00,
    "departure_time": "2025-12-26T09:00:00Z"
  }
}
```

---

### 9.7 Delete Route

**Endpoint:** `DELETE /driver/routes/:route_id`

**Description:** Delete a route (cannot delete if has active assignments)

**Authentication:** Required (Bearer Token, role: driver)

**Success Response:** `200 OK`
```json
{
  "success": true,
  "message": "Route deleted successfully"
}
```

**Error Response:**
- `409 Conflict` - Route has active assignments

---

## 10. Shipping Requests (Marketplace)

### 10.1 Create Request (Coordinates)

**Endpoint:** `POST /shipping-requests`

**Description:** Buyer posts shipping need using coordinates

**Authentication:** Required (Bearer Token)

**Request Body:**
```json
{
  "pickup_lat": "float64",            // Required
  "pickup_long": "float64",           // Required
  "pickup_address": "string",         // Required
  "dest_lat": "float64",              // Required
  "dest_long": "float64",             // Required
  "dest_address": "string",           // Required
  "weight_kg": "float64",             // Required
  "max_budget": "float64",            // Required
  "pickup_time_start": "string",      // Required, format: "YYYY-MM-DD HH:MM"
  "pickup_time_end": "string",        // Required, format: "YYYY-MM-DD HH:MM"
  "expected_delivery": "string",      // Required, format: "YYYY-MM-DD HH:MM"
  "flexible_route": "boolean"         // Optional, default: true
}
```

**Success Response:** `201 Created`
```json
{
  "success": true,
  "message": "Shipping request created",
  "data": {
    "id": "uuid",
    "user_id": "uuid",
    "pickup_lat": -7.5,
    "pickup_long": 110.0,
    "pickup_address": "Desa Dieng, Wonosobo",
    "dest_lat": -6.2,
    "dest_long": 106.8,
    "dest_address": "Jakarta Pusat",
    "weight_kg": 50.0,
    "max_budget": 150000.00,
    "pickup_time_start": "2025-12-26T08:00:00Z",
    "pickup_time_end": "2025-12-26T12:00:00Z",
    "expected_delivery": "2025-12-27T15:00:00Z",
    "flexible_route": true,
    "status": "OPEN",
    "created_at": "2025-12-26T00:00:00Z"
  }
}
```

---

### 10.2 Create Request (Address IDs)

**Endpoint:** `POST /shipping-requests`

**Description:** Buyer posts shipping need using saved addresses

**Authentication:** Required (Bearer Token)

**Request Body:**
```json
{
  "pickup_address_id": "integer",     // Required
  "destination_address_id": "integer", // Required
  "weight_kg": "float64",             // Required
  "max_budget": "float64",            // Required
  "pickup_time_start": "string",      // Required
  "pickup_time_end": "string",        // Required
  "expected_delivery": "string",      // Required
  "flexible_route": "boolean"         // Optional
}
```

**Note:** System automatically fetches coordinates from addresses

**Success Response:** `201 Created` (same format as 10.1)

---

### 10.3 Get My Requests

**Endpoint:** `GET /shipping-requests`

**Description:** Get all shipping requests created by the authenticated user

**Authentication:** Required (Bearer Token)

**Success Response:** `200 OK`
```json
{
  "success": true,
  "data": [
    {
      "id": "uuid",
      "pickup_address": "Desa Dieng, Wonosobo",
      "dest_address": "Jakarta Pusat",
      "weight_kg": 50.0,
      "max_budget": 150000.00,
      "status": "OPEN",
      "matched_route_id": null,
      "created_at": "2025-12-26T00:00:00Z"
    }
  ]
}
```

**Request Statuses:**
- `OPEN` - Looking for driver
- `MATCHED` - Found suitable routes
- `ACCEPTED` - Accepted by driver
- `IN_TRANSIT` - Being delivered
- `DELIVERED` - Delivered
- `CANCELLED` - Cancelled

---

### 10.4 Get Request Details

**Endpoint:** `GET /shipping-requests/:request_id`

**Description:** Get detailed information about a shipping request

**Authentication:** Required (Bearer Token)

**Success Response:** `200 OK`
```json
{
  "success": true,
  "data": {
    "id": "uuid",
    "user_id": "uuid",
    "user": {
      "name": "John Buyer",
      "phone_number": "081234567890"
    },
    "pickup_lat": -7.5,
    "pickup_long": 110.0,
    "pickup_address": "Desa Dieng, Wonosobo",
    "dest_lat": -6.2,
    "dest_long": 106.8,
    "dest_address": "Jakarta Pusat",
    "weight_kg": 50.0,
    "max_budget": 150000.00,
    "pickup_time_start": "2025-12-26T08:00:00Z",
    "pickup_time_end": "2025-12-26T12:00:00Z",
    "expected_delivery": "2025-12-27T15:00:00Z",
    "flexible_route": true,
    "status": "OPEN",
    "created_at": "2025-12-26T00:00:00Z"
  }
}
```

---

### 10.5 Find Matching Routes

**Endpoint:** `GET /shipping-requests/:request_id/available-routes`

**Description:** Get driver routes that match this shipping request

**Authentication:** Required (Bearer Token)

**Success Response:** `200 OK`
```json
{
  "success": true,
  "data": {
    "request_id": "uuid",
    "matching_routes": [
      {
        "route_id": "uuid",
        "driver": {
          "name": "Driver John",
          "phone_number": "081234567891",
          "rating": 4.8
        },
        "vehicle_type": "PICKUP",
        "max_capacity_kg": 500.0,
        "available_kg": 350.0,
        "origin_address": "Wonosobo, Jawa Tengah",
        "dest_address": "Jakarta Pusat",
        "departure_time": "2025-12-26T08:00:00Z",
        "estimated_arrival": "2025-12-26T18:00:00Z",
        "min_price_per_kg": 2000.00,
        "estimated_price": 100000.00,
        "match_score": 95,
        "deviation_km": 5.2,
        "fits_budget": true,
        "fits_schedule": true,
        "fits_capacity": true
      }
    ]
  }
}
```

---

### 10.6 Accept Driver Route

**Endpoint:** `POST /shipping-requests/:request_id/accept-route/:route_id`

**Description:** Buyer accepts a driver's route

**Authentication:** Required (Bearer Token)

**Success Response:** `200 OK`
```json
{
  "success": true,
  "message": "Route accepted successfully",
  "data": {
    "assignment_id": 1,
    "request_id": "uuid",
    "route_id": "uuid",
    "driver": {
      "name": "Driver John",
      "phone_number": "081234567891"
    },
    "agreed_price": 100000.00,
    "pickup_time": "2025-12-26T08:00:00Z",
    "estimated_delivery": "2025-12-26T18:00:00Z",
    "status": "ACCEPTED"
  }
}
```

**System Actions:**
Same as driver accepting request (creates RouteAssignment, updates capacities)

---

### 10.7 Update Request

**Endpoint:** `PUT /shipping-requests/:request_id`

**Description:** Update shipping request details (only OPEN requests)

**Authentication:** Required (Bearer Token)

**Request Body:** (All fields optional)
```json
{
  "max_budget": "float64",
  "pickup_time_start": "string",
  "pickup_time_end": "string",
  "expected_delivery": "string"
}
```

**Success Response:** `200 OK`
```json
{
  "success": true,
  "message": "Request updated successfully",
  "data": {
    "id": "uuid",
    "max_budget": 180000.00,
    "pickup_time_end": "2025-12-26T14:00:00Z"
  }
}
```

**Error Response:**
- `400 Bad Request` - Cannot update non-OPEN requests

---

### 10.8 Delete Request

**Endpoint:** `DELETE /shipping-requests/:request_id`

**Description:** Delete a shipping request (only OPEN requests)

**Authentication:** Required (Bearer Token)

**Success Response:** `200 OK`
```json
{
  "success": true,
  "message": "Request deleted successfully"
}
```

**Error Response:**
- `400 Bad Request` - Cannot delete non-OPEN requests

---

## 11. Common Data Types

### User Object
```json
{
  "id": "uuid",
  "name": "string",
  "email": "string",
  "phone_number": "string",
  "role": "string"         // "buyer", "driver", "petani", "admin"
}
```

### Address Object
```json
{
  "id": "integer",
  "user_id": "uuid",
  "label": "string",
  "full_address": "string",
  "city": "string",
  "district": "string",
  "province": "string",
  "postal_code": "string",
  "latitude": "float64",
  "longitude": "float64",
  "is_default": "boolean"
}
```

### Product Object
```json
{
  "id": "integer",
  "seller_id": "uuid",
  "name": "string",
  "description": "string",
  "price_per_kg": "float64",
  "available_qty": "float64",
  "origin_address_id": "integer"
}
```

### Vehicle Types
- `MOTOR` - Max capacity: 50 kg
- `PICKUP` - Max capacity: 500 kg
- `TRUCK` - Max capacity: 2000 kg

### Date/Time Format
- Date only: `YYYY-MM-DD` (e.g., "2025-12-26")
- Date and time: `YYYY-MM-DD HH:MM` (e.g., "2025-12-26 08:00")
- ISO 8601 (in responses): `YYYY-MM-DDTHH:MM:SSZ`

---

## 12. Error Responses

### Standard Error Format
```json
{
  "success": false,
  "error": {
    "code": "string",           // Error code for programmatic handling
    "message": "string",        // Human-readable error message
    "details": {}               // Optional additional details
  }
}
```

### Common HTTP Status Codes

**400 Bad Request**
```json
{
  "success": false,
  "error": {
    "code": "INVALID_INPUT",
    "message": "Invalid request parameters",
    "details": {
      "field": "email",
      "reason": "Invalid email format"
    }
  }
}
```

**401 Unauthorized**
```json
{
  "success": false,
  "error": {
    "code": "UNAUTHORIZED",
    "message": "Authentication required"
  }
}
```

**403 Forbidden**
```json
{
  "success": false,
  "error": {
    "code": "FORBIDDEN",
    "message": "Insufficient permissions"
  }
}
```

**404 Not Found**
```json
{
  "success": false,
  "error": {
    "code": "NOT_FOUND",
    "message": "Resource not found"
  }
}
```

**409 Conflict**
```json
{
  "success": false,
  "error": {
    "code": "CONFLICT",
    "message": "Resource already exists or state conflict",
    "details": {
      "reason": "Email already registered"
    }
  }
}
```

**500 Internal Server Error**
```json
{
  "success": false,
  "error": {
    "code": "INTERNAL_ERROR",
    "message": "An unexpected error occurred"
  }
}
```

### Common Error Codes

| Code | Description |
|------|-------------|
| `INVALID_INPUT` | Request validation failed |
| `UNAUTHORIZED` | Missing or invalid authentication |
| `FORBIDDEN` | Insufficient permissions for action |
| `NOT_FOUND` | Requested resource not found |
| `ALREADY_EXISTS` | Resource already exists |
| `INSUFFICIENT_BALANCE` | Wallet balance too low |
| `INSUFFICIENT_STOCK` | Product out of stock |
| `INVALID_STATUS` | Operation not allowed in current status |
| `CAPACITY_EXCEEDED` | Vehicle capacity exceeded |
| `SCHEDULE_CONFLICT` | Time schedule conflict |
| `INTERNAL_ERROR` | Server error |

---

## Authentication Header

For all endpoints that require authentication, include the JWT token in the Authorization header:

```
Authorization: Bearer <your_jwt_token>
```

Example:
```bash
curl -X GET http://localhost:3000/api/v1/addresses \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

---

## Pagination

Endpoints that return lists support pagination with query parameters:

- `page` - Page number (default: 1)
- `limit` - Items per page (default: 20, max: 100)

**Pagination Response Format:**
```json
{
  "success": true,
  "data": {
    "items": [...],
    "pagination": {
      "page": 1,
      "limit": 20,
      "total": 150,
      "total_pages": 8
    }
  }
}
```

---

## Notes for Frontend Developers

### 1. **Token Management**
- Save JWT token after login/register
- Include in all authenticated requests
- Handle 401 responses by redirecting to login
- Implement token refresh mechanism if needed

### 2. **Role-Based Features**
- **Buyer**: Can browse products, create cart, checkout, create shipping requests
- **Driver**: Can create routes, accept shipping requests, view earnings
- **Petani (Seller)**: Can create/manage products, view sales
- Check user role from login response to show appropriate UI

### 3. **Address Flow**
1. User creates addresses first
2. Use `address_id` in checkout and shipping estimates
3. Set one address as default for faster checkout

### 4. **Cart to Order Flow**
1. Add items to cart → `POST /cart/items`
2. View cart → `GET /cart`
3. Get shipping estimate → `POST /shipping/estimate-by-address`
4. Checkout → `POST /checkout`
5. Pay → `POST /orders/:id/pay`

### 5. **Driver Marketplace Flow (Driver)**
1. Driver registers route → `POST /driver/routes`
2. Find matching requests → `GET /driver/routes/:id/available-requests`
3. Accept request → `POST /driver/routes/:id/accept-request/:request_id`
4. Track earnings and assignments

### 6. **Shipping Marketplace Flow (Buyer)**
1. Create shipping request → `POST /shipping-requests`
2. Find matching routes → `GET /shipping-requests/:id/available-routes`
3. Accept route → `POST /shipping-requests/:id/accept-route/:route_id`
4. Track delivery status

### 7. **Real-time Updates**
Consider implementing WebSocket or polling for:
- Order status changes
- Driver location updates
- New matching routes/requests
- Wallet balance updates

### 8. **Error Handling**
Always check `success` field in response:
```javascript
if (response.success) {
  // Handle success
  const data = response.data;
} else {
  // Handle error
  const error = response.error;
  showError(error.message);
}
```

### 9. **Validation**
Client-side validation should match backend rules:
- Email format validation
- Phone number format
- Minimum password length (6 chars)
- Weight/quantity must be > 0
- Required fields marked in documentation

### 10. **Coordinate Handling**
- Use HTML5 Geolocation API to get user location
- Integrate Google Maps / Mapbox for address selection
- Store both address string and lat/long coordinates

---

## Health Check

**Endpoint:** `GET /health` (no `/api/v1` prefix)

**Description:** Check API and database connection status

**Authentication:** None

**Success Response:** `200 OK`
```json
{
  "status": "healthy",
  "database": "connected",
  "timestamp": "2025-12-26T00:00:00Z"
}
```

---

## Test Credentials

For development/testing:

```
Buyer:
Email: buyer@test.com
Password: password123

Driver:
Email: driver@test.com
Password: password123

Petani (Seller):
Email: petani@test.com
Password: password123
```

---

**Last Updated:** 2025-12-26  
**API Version:** 2.0  
**Base URL:** http://localhost:3000/api/v1
