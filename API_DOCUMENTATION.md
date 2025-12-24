# ReadyDish Backend API Documentation

## Table of Contents

1. [Base Configuration](#base-configuration)
2. [Authentication Endpoints](#authentication-endpoints)
3. [Dish Management Endpoints](#dish-management-endpoints)
4. [Cart Management Endpoints](#cart-management-endpoints)
5. [Order Management Endpoints](#order-management-endpoints)
6. [Admin Endpoints](#admin-endpoints)
7. [Error Handling](#error-handling)
8. [Rate Limiting](#rate-limiting)

---

## Base Configuration

### Base URL
```
http://localhost:8080/api/v1
```

### Common Headers
All authenticated requests require:
```
Authorization: Bearer <JWT_TOKEN>
Content-Type: application/json
```

### Response Format
All successful responses follow this structure:
```json
{
  "success": true,
  "data": { ... },
  "message": "Optional success message"
}
```

Error responses:
```json
{
  "success": false,
  "error": "Error message",
  "errors": {
    "field": "Error message"
  }
}
```

---

## Authentication Endpoints

### 1. User Registration

**Endpoint:** `POST /api/v1/auth/signup`

**Description:** Register a new customer account

**Headers:** None required

**Rate Limiting:** 3 requests per hour per IP

**Request Body:**
```json
{
  "name": "John Doe",
  "email": "john@example.com",
  "password": "securepassword123"
}
```

**Validation Rules:**
- `name`: Required, minimum 2 characters
- `email`: Required, valid email format, must be unique
- `password`: Required, minimum 6 characters

**Success Response (201 Created):**
```json
{
  "success": true,
  "data": {
    "user": {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "name": "John Doe",
      "email": "john@example.com",
      "role": "customer",
      "createdAt": "2024-01-15T10:30:00Z"
    },
    "message": "Account created successfully"
  }
}
```

**Error Responses:**

**400 Bad Request** - Validation Error:
```json
{
  "success": false,
  "error": "Validation failed",
  "errors": {
    "email": "email is already registered",
    "password": "password must be at least 6 characters"
  }
}
```

**429 Too Many Requests** - Rate Limit:
```json
{
  "success": false,
  "error": "Too many signup attempts. Please try again later."
}
```

---

### 2. User Login

**Endpoint:** `POST /api/v1/auth/login`

**Description:** Authenticate user and receive JWT token

**Headers:** None required

**Rate Limiting:** 5 requests per 15 minutes per IP

**Request Body:**
```json
{
  "email": "john@example.com",
  "password": "securepassword123"
}
```

**Success Response (200 OK):**
```json
{
  "success": true,
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "name": "John Doe",
      "email": "john@example.com",
      "role": "customer"
    }
  }
}
```

**Error Responses:**

**401 Unauthorized** - Invalid Credentials:
```json
{
  "success": false,
  "error": "Invalid email or password"
}
```

**429 Too Many Requests** - Rate Limit:
```json
{
  "success": false,
  "error": "Too many login attempts. Please try again in 15 minutes."
}
```

---

### 3. Forgot Password

**Endpoint:** `POST /api/v1/auth/forgot-password`

**Description:** Send password reset email (returns success even if email doesn't exist for security)

**Headers:** None required

**Rate Limiting:** 3 requests per hour per IP

**Request Body:**
```json
{
  "email": "john@example.com"
}
```

**Success Response (200 OK):**
```json
{
  "success": true,
  "data": {
    "message": "Password reset email sent. Please check your inbox."
  }
}
```

**Error Responses:**

**429 Too Many Requests** - Rate Limit:
```json
{
  "success": false,
  "error": "Too many reset requests. Please try again later."
}
```

---

### 4. Reset Password

**Endpoint:** `POST /api/v1/auth/reset-password`

**Description:** Reset password with token from email

**Headers:** None required

**Request Body:**
```json
{
  "token": "reset_token_from_email",
  "newPassword": "newsecurepassword123"
}
```

**Success Response (200 OK):**
```json
{
  "success": true,
  "data": {
    "message": "Password reset successfully"
  }
}
```

**Error Responses:**

**400 Bad Request** - Invalid Token or Weak Password:
```json
{
  "success": false,
  "error": "Invalid or expired reset token"
}
```

---

## Dish Management Endpoints

### 5. Get All Dishes (with Pagination & Search)

**Endpoint:** `GET /api/v1/dishes`

**Description:** Retrieve paginated list of dishes with optional search and filters

**Headers:** Optional (Authentication for personalized results)

**Query Parameters:**
- `page` (integer, optional, default: 1): Page number
- `limit` (integer, optional, default: 10, max: 100): Items per page
- `search` (string, optional): Search by dish name (case-insensitive)
- `minPrice` (number, optional): Minimum price filter
- `maxPrice` (number, optional): Maximum price filter
- `isAvailable` (boolean, optional): Filter by availability (true/false)

**Example Request:**
```
GET /api/v1/dishes?page=1&limit=10&search=salmon&minPrice=10&maxPrice=30&isAvailable=true
```

**Success Response (200 OK):**
```json
{
  "success": true,
  "data": {
    "dishes": [
      {
        "id": "550e8400-e29b-41d4-a716-446655440000",
        "name": "Grilled Salmon with Herbs",
        "description": "Fresh Atlantic salmon grilled to perfection",
        "price": 24.99,
        "imageURL": "https://example.com/salmon.jpg",
        "isAvailable": true,
        "createdAt": "2024-01-10T08:00:00Z",
        "updatedAt": "2024-01-12T10:00:00Z"
      }
    ],
    "meta": {
      "page": 1,
      "limit": 10,
      "total": 25,
      "totalPages": 3
    }
  }
}
```

**Error Responses:**

**400 Bad Request** - Invalid Query Parameters:
```json
{
  "success": false,
  "error": "Invalid pagination parameters"
}
```

---

### 6. Get Dish by ID

**Endpoint:** `GET /api/v1/dishes/:id`

**Description:** Retrieve single dish details

**Headers:** Optional

**URL Parameters:**
- `id` (string, required): Dish ID (UUID)

**Success Response (200 OK):**
```json
{
  "success": true,
  "data": {
    "dish": {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "name": "Grilled Salmon with Herbs",
      "description": "Fresh Atlantic salmon grilled to perfection",
      "price": 24.99,
      "imageURL": "https://example.com/salmon.jpg",
      "isAvailable": true,
      "createdAt": "2024-01-10T08:00:00Z",
      "updatedAt": "2024-01-12T10:00:00Z"
    }
  }
}
```

**Error Responses:**

**404 Not Found:**
```json
{
  "success": false,
  "error": "Dish not found"
}
```

---

## Cart Management Endpoints

### 7. Get Cart

**Endpoint:** `GET /api/v1/cart`

**Description:** Retrieve current user's cart with all items and totals

**Headers:** Required (Authorization)

**Success Response (200 OK):**
```json
{
  "success": true,
  "data": {
    "cart": {
      "items": [
        {
          "dish": {
            "id": "550e8400-e29b-41d4-a716-446655440000",
            "name": "Grilled Salmon",
            "description": "Fresh Atlantic salmon grilled to perfection",
            "price": 24.99,
            "imageURL": "https://example.com/salmon.jpg",
            "isAvailable": true
          },
          "quantity": 2
        }
      ],
      "totalItems": 2,
      "totalPrice": 49.98
    }
  }
}
```

**Note:** Unavailable dishes are automatically filtered out from the cart response.

**Error Responses:**

**401 Unauthorized:**
```json
{
  "success": false,
  "error": "Authentication required"
}
```

---

### 8. Update Cart

**Endpoint:** `PUT /api/v1/cart`

**Description:** Update cart items (replaces entire cart with new items)

**Headers:** Required (Authorization)

**Request Body:**
```json
{
  "items": [
    {
      "dishId": "550e8400-e29b-41d4-a716-446655440000",
      "quantity": 2
    },
    {
      "dishId": "660e8400-e29b-41d4-a716-446655440001",
      "quantity": 1
    }
  ]
}
```

**Validation Rules:**
- `items`: Required, array of cart items
- `dishId`: Required, must exist and be available
- `quantity`: Required, minimum 1

**Success Response (200 OK):**
```json
{
  "success": true,
  "data": {
    "cart": {
      "items": [
        {
          "dish": {
            "id": "550e8400-e29b-41d4-a716-446655440000",
            "name": "Grilled Salmon",
            "description": "...",
            "price": 24.99,
            "imageURL": "...",
            "isAvailable": true
          },
          "quantity": 2
        },
        {
          "dish": {
            "id": "660e8400-e29b-41d4-a716-446655440001",
            "name": "Pasta Carbonara",
            "description": "...",
            "price": 18.50,
            "imageURL": "...",
            "isAvailable": true
          },
          "quantity": 1
        }
      ],
      "totalItems": 3,
      "totalPrice": 68.48
    }
  }
}
```

**Error Responses:**

**400 Bad Request** - Invalid Items:
```json
{
  "success": false,
  "error": "Invalid cart items",
  "errors": {
    "items": "dish not found or unavailable"
  }
}
```

**401 Unauthorized:**
```json
{
  "success": false,
  "error": "Authentication required"
}
```

---

### 9. Clear Cart

**Endpoint:** `DELETE /api/v1/cart`

**Description:** Remove all items from cart

**Headers:** Required (Authorization)

**Success Response (200 OK):**
```json
{
  "success": true,
  "data": {
    "message": "Cart cleared successfully"
  }
}
```

**Error Responses:**

**401 Unauthorized:**
```json
{
  "success": false,
  "error": "Authentication required"
}
```

---

## Order Management Endpoints

### 10. Place Order

**Endpoint:** `POST /api/v1/orders`

**Description:** Create a new order from cart items

**Headers:** Required (Authorization)

**Request Body:**
```json
{
  "items": [
    {
      "dishId": "550e8400-e29b-41d4-a716-446655440000",
      "quantity": 2
    }
  ],
  "deliveryAddress": {
    "street": "123 Main Street",
    "city": "New York",
    "state": "NY",
    "zipCode": "10001",
    "phoneNumber": "(555) 123-4567"
  }
}
```

**Validation Rules:**
- `items`: Required, array of items (must not be empty)
- `deliveryAddress`: Required, all fields required
- `zipCode`: Valid US format (5 digits or 5+4 format: `12345` or `12345-6789`)
- `phoneNumber`: Valid US format (accepts various formats: `(555) 123-4567`, `555-123-4567`, `5551234567`)

**Success Response (201 Created):**
```json
{
  "success": true,
  "data": {
    "order": {
      "id": "ORD-550e8400",
      "userId": "550e8400-e29b-41d4-a716-446655440000",
      "items": [
        {
          "dishId": "550e8400-e29b-41d4-a716-446655440000",
          "dishName": "Grilled Salmon",
          "quantity": 2,
          "price": 24.99
        }
      ],
      "totalAmount": 54.97,
      "status": "placed",
      "deliveryAddress": {
        "street": "123 Main Street",
        "city": "New York",
        "state": "NY",
        "zipCode": "10001",
        "phoneNumber": "(555) 123-4567"
      },
      "createdAt": "2024-01-15T12:00:00Z"
    }
  }
}
```

**Note:** Cart is automatically cleared after successful order placement.

**Error Responses:**

**400 Bad Request** - Validation Error:
```json
{
  "success": false,
  "error": "Validation failed",
  "errors": {
    "deliveryAddress": "Invalid zip code format",
    "items": "Cart is empty"
  }
}
```

**401 Unauthorized:**
```json
{
  "success": false,
  "error": "Authentication required"
}
```

---

### 11. Get My Orders

**Endpoint:** `GET /api/v1/orders`

**Description:** Get current user's order history with pagination

**Headers:** Required (Authorization)

**Query Parameters:**
- `page` (integer, optional, default: 1): Page number
- `limit` (integer, optional, default: 10, max: 100): Items per page
- `status` (string, optional): Filter by order status

**Valid Status Values:**
- `placed`
- `preparing`
- `ready`
- `out_for_delivery`
- `delivered`
- `cancelled`

**Example Request:**
```
GET /api/v1/orders?page=1&limit=10&status=delivered
```

**Success Response (200 OK):**
```json
{
  "success": true,
  "data": {
    "orders": [
      {
        "id": "ORD-550e8400",
        "userId": "550e8400-e29b-41d4-a716-446655440000",
        "items": [
          {
            "dishId": "550e8400-e29b-41d4-a716-446655440000",
            "dishName": "Grilled Salmon",
            "quantity": 2,
            "price": 24.99
          }
        ],
        "totalAmount": 54.97,
        "status": "delivered",
        "deliveryAddress": {
          "street": "123 Main Street",
          "city": "New York",
          "state": "NY",
          "zipCode": "10001",
          "phoneNumber": "(555) 123-4567"
        },
        "createdAt": "2024-01-15T12:00:00Z",
        "updatedAt": "2024-01-15T14:30:00Z"
      }
    ],
    "meta": {
      "page": 1,
      "limit": 10,
      "total": 15,
      "totalPages": 2
    }
  }
}
```

**Error Responses:**

**401 Unauthorized:**
```json
{
  "success": false,
  "error": "Authentication required"
}
```

---

### 12. Get Order by ID

**Endpoint:** `GET /api/v1/orders/:id`

**Description:** Get detailed order information (users can only view their own orders, admins can view any)

**Headers:** Required (Authorization)

**URL Parameters:**
- `id` (string, required): Order ID

**Success Response (200 OK):**
```json
{
  "success": true,
  "data": {
    "order": {
      "id": "ORD-550e8400",
      "userId": "550e8400-e29b-41d4-a716-446655440000",
      "items": [
        {
          "dishId": "550e8400-e29b-41d4-a716-446655440000",
          "dishName": "Grilled Salmon",
          "quantity": 2,
          "price": 24.99
        }
      ],
      "totalAmount": 54.97,
      "status": "delivered",
      "deliveryAddress": {
        "street": "123 Main Street",
        "city": "New York",
        "state": "NY",
        "zipCode": "10001",
        "phoneNumber": "(555) 123-4567"
      },
      "createdAt": "2024-01-15T12:00:00Z",
      "updatedAt": "2024-01-15T14:30:00Z"
    }
  }
}
```

**Error Responses:**

**403 Forbidden** - Not Order Owner:
```json
{
  "success": false,
  "error": "You don't have permission to view this order"
}
```

**404 Not Found:**
```json
{
  "success": false,
  "error": "Order not found"
}
```

---

## Admin Endpoints

### 13. Get All Orders (Admin)

**Endpoint:** `GET /api/v1/admin/orders`

**Description:** Get all orders across all users (admin only)

**Headers:** Required (Authorization - Admin role)

**Query Parameters:**
- `page` (integer, optional, default: 1): Page number
- `limit` (integer, optional, default: 10, max: 100): Items per page
- `status` (string, optional): Filter by order status
- `userId` (string, optional): Filter by user ID

**Example Request:**
```
GET /api/v1/admin/orders?page=1&limit=10&status=placed&userId=550e8400-e29b-41d4-a716-446655440000
```

**Success Response (200 OK):**
```json
{
  "success": true,
  "data": {
    "orders": [
      {
        "id": "ORD-550e8400",
        "userId": "550e8400-e29b-41d4-a716-446655440000",
        "items": [
          {
            "dishId": "550e8400-e29b-41d4-a716-446655440000",
            "dishName": "Grilled Salmon",
            "quantity": 2,
            "price": 24.99
          }
        ],
        "totalAmount": 54.97,
        "status": "placed",
        "deliveryAddress": {
          "street": "123 Main Street",
          "city": "New York",
          "state": "NY",
          "zipCode": "10001",
          "phoneNumber": "(555) 123-4567"
        },
        "createdAt": "2024-01-15T12:00:00Z"
      }
    ],
    "meta": {
      "page": 1,
      "limit": 10,
      "total": 50,
      "totalPages": 5
    }
  }
}
```

**Error Responses:**

**401 Unauthorized:**
```json
{
  "success": false,
  "error": "Authentication required"
}
```

**403 Forbidden** - Not Admin:
```json
{
  "success": false,
  "error": "Admin access required"
}
```

---

### 14. Update Order Status (Admin)

**Endpoint:** `PUT /api/v1/admin/orders/:id/status`

**Description:** Update order status (admin only)

**Headers:** Required (Authorization - Admin role)

**URL Parameters:**
- `id` (string, required): Order ID

**Request Body:**
```json
{
  "status": "preparing"
}
```

**Valid Status Values:**
- `placed`
- `preparing`
- `ready`
- `out_for_delivery`
- `delivered`
- `cancelled`

**Success Response (200 OK):**
```json
{
  "success": true,
  "data": {
    "order": {
      "id": "ORD-550e8400",
      "userId": "550e8400-e29b-41d4-a716-446655440000",
      "items": [...],
      "totalAmount": 54.97,
      "status": "preparing",
      "deliveryAddress": {...},
      "createdAt": "2024-01-15T12:00:00Z",
      "updatedAt": "2024-01-15T13:00:00Z"
    },
    "message": "Order status updated successfully"
  }
}
```

**Error Responses:**

**400 Bad Request** - Invalid Status:
```json
{
  "success": false,
  "error": "Invalid order status"
}
```

**403 Forbidden** - Not Admin:
```json
{
  "success": false,
  "error": "Admin access required"
}
```

**404 Not Found:**
```json
{
  "success": false,
  "error": "Order not found"
}
```

---

## Health Check Endpoint

### 15. Health Check

**Endpoint:** `GET /health`

**Description:** Check if the server is running

**Headers:** None required

**Success Response (200 OK):**
```json
{
  "status": "ok",
  "timestamp": {}
}
```

---

## Error Handling

### HTTP Status Codes

| Code | Description | Usage |
|------|-------------|-------|
| 200 | OK | Successful GET, PUT, DELETE requests |
| 201 | Created | Successful POST request (resource created) |
| 400 | Bad Request | Validation errors, invalid input |
| 401 | Unauthorized | Missing or invalid authentication token |
| 403 | Forbidden | Authenticated but insufficient permissions |
| 404 | Not Found | Resource doesn't exist |
| 429 | Too Many Requests | Rate limit exceeded |
| 500 | Internal Server Error | Server-side error |

### Error Response Format

All error responses follow this structure:

```json
{
  "success": false,
  "error": "Main error message",
  "errors": {
    "fieldName": "Field-specific error message"
  }
}
```

### Common Error Scenarios

#### Validation Errors (400)
```json
{
  "success": false,
  "error": "Validation failed",
  "errors": {
    "email": "Invalid email format",
    "password": "password must be at least 6 characters"
  }
}
```

#### Authentication Errors (401)
```json
{
  "success": false,
  "error": "Invalid or expired token"
}
```

#### Authorization Errors (403)
```json
{
  "success": false,
  "error": "You don't have permission to perform this action"
}
```

#### Rate Limiting (429)
```json
{
  "success": false,
  "error": "Too many requests. Please try again in 15 minutes."
}
```

---

## Rate Limiting

### Endpoints with Rate Limiting

- **Authentication Endpoints:**
  - `/auth/login`: 5 requests per 15 minutes per IP
  - `/auth/signup`: 3 requests per hour per IP
  - `/auth/forgot-password`: 3 requests per hour per IP

### Rate Limit Headers

When rate limit is approaching:
```
X-RateLimit-Limit: 5
X-RateLimit-Remaining: 2
X-RateLimit-Reset: 1642248000
```

---

## Pagination

All list endpoints support pagination with these query parameters:

- `page`: Page number (default: 1, minimum: 1)
- `limit`: Items per page (default: 10, maximum: 100)

Response includes pagination metadata:
```json
{
  "meta": {
    "page": 1,
    "limit": 10,
    "total": 50,
    "totalPages": 5
  }
}
```

---

## Authentication

### JWT Token

- **Expiration:** 24 hours
- **Format:** Bearer token in Authorization header
- **Usage:** Include in all protected endpoints

### Getting a Token

1. Register a new account via `POST /api/v1/auth/signup`
2. Or login via `POST /api/v1/auth/login`
3. Use the returned `token` in subsequent requests

### Example Authenticated Request

```bash
curl -X GET http://localhost:8080/api/v1/cart \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." \
  -H "Content-Type: application/json"
```

---

## Data Types

### Order Status Enum
- `placed` - Order has been placed
- `preparing` - Order is being prepared
- `ready` - Order is ready for pickup/delivery
- `out_for_delivery` - Order is out for delivery
- `delivered` - Order has been delivered
- `cancelled` - Order has been cancelled

### User Roles
- `customer` - Regular customer (default)
- `admin` - Administrator with full access

### Timestamps
All timestamps are in ISO 8601 format (UTC):
```
2024-01-15T12:00:00Z
```

### Monetary Values
All prices are in USD, stored as decimals with 2 decimal places.

---

## Notes

- All timestamps are in ISO 8601 format (UTC)
- All monetary values are in USD, stored as decimals
- Order IDs follow format: `ORD-{uuid}` (first 8 characters of UUID)
- User IDs and Dish IDs are UUIDs
- Image URLs should be validated and stored securely
- Cart is automatically cleared after successful order placement
- Unavailable dishes are filtered out from cart responses

---

## Example API Workflow

### 1. Register and Login
```bash
# Register
curl -X POST http://localhost:8080/api/v1/auth/signup \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com",
    "password": "password123"
  }'

# Login
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john@example.com",
    "password": "password123"
  }'
# Response contains token
```

### 2. Browse Dishes
```bash
curl -X GET "http://localhost:8080/api/v1/dishes?page=1&limit=10&search=salmon"
```

### 3. Add to Cart
```bash
curl -X PUT http://localhost:8080/api/v1/cart \
  -H "Authorization: Bearer <TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{
    "items": [
      {"dishId": "550e8400-e29b-41d4-a716-446655440000", "quantity": 2}
    ]
  }'
```

### 4. Place Order
```bash
curl -X POST http://localhost:8080/api/v1/orders \
  -H "Authorization: Bearer <TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{
    "items": [
      {"dishId": "550e8400-e29b-41d4-a716-446655440000", "quantity": 2}
    ],
    "deliveryAddress": {
      "street": "123 Main St",
      "city": "New York",
      "state": "NY",
      "zipCode": "10001",
      "phoneNumber": "(555) 123-4567"
    }
  }'
```

### 5. View Orders
```bash
curl -X GET "http://localhost:8080/api/v1/orders?page=1&limit=10" \
  -H "Authorization: Bearer <TOKEN>"
```

---

**Last Updated:** December 2024

