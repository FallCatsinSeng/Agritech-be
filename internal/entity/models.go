package entity

import (
	"time"

	"gorm.io/gorm"
)

// Enums
const (
	// Service Types
	ServiceTypeSolo = "SOLO"   // Sendirian
	ServiceTypePool = "POOL"   // Gabung dengan order lain

	// Vehicle Types
	VehicleMotor  = "MOTOR"
	VehiclePickup = "PICKUP"
	VehicleTruck  = "TRUCK"

	// User Roles
	RoleAdmin  = "admin"
	RolePetani = "petani"
	RoleDriver = "driver"
	RoleBuyer  = "buyer"

	// Order Statuses
	StatusDraft           = "DRAFT"            // User masih di cart
	StatusWaitingPool     = "WAITING_POOL"     // Mencari teman pool
	StatusPoolConfirmed   = "POOL_CONFIRMED"   // Pool terbentuk, siap bayar
	StatusPoolTimeoutSolo = "POOL_TIMEOUT_SOLO" // Timeout, upgraded to SOLO
	StatusWaitingPayment  = "WAITING_PAYMENT"  // Belum bayar
	StatusPaid            = "PAID_WAITING_HARVEST"
	StatusReadyToPickup   = "READY_TO_PICKUP"
	StatusDriverAssigned  = "DRIVER_ASSIGNED"
	StatusInTransit       = "IN_TRANSIT"
	StatusDelivered       = "DELIVERED"
	StatusCompleted       = "COMPLETED"
	StatusDispute         = "DISPUTE"
	StatusCancelled       = "CANCELLED"

	// Pool Status
	PoolStatusForming     = "FORMING"     // Masih mencari peserta
	PoolStatusConfirmed   = "CONFIRMED"   // Sudah cukup peserta
	PoolStatusInTransit   = "IN_TRANSIT"
	PoolStatusCompleted   = "COMPLETED"

	// Wallet Transaction Types
	TrxTopUp      = "TOPUP"
	TrxPayment    = "PAYMENT"
	TrxIncome     = "INCOME"
	TrxWithdrawal = "WITHDRAWAL"
	TrxRefund     = "REFUND"
)

// User - Actor dalam sistem
type User struct {
	ID        string         `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	Name      string         `json:"name"`
	Email     string         `gorm:"uniqueIndex" json:"email"`
	Password  string         `json:"-"`
	Phone     string         `json:"phone_number"`
	Role      string         `json:"role"`
	Addresses []Address      `gorm:"foreignKey:UserID" json:"addresses"`
	Wallet    Wallet         `gorm:"foreignKey:UserID" json:"wallet"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// Address - Alamat lengkap untuk routing
type Address struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	UserID      string         `json:"user_id"`
	Label       string         `json:"label"`
	FullAddress string         `json:"full_address"`
	City        string         `json:"city"`
	District    string         `json:"district"`
	Province    string         `json:"province"`
	PostalCode  string         `json:"postal_code"`
	Latitude    float64        `json:"latitude"`
	Longitude   float64        `json:"longitude"`
	IsDefault   bool           `json:"is_default"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// Product - Produk pertanian
type Product struct {
	ID              uint           `gorm:"primaryKey" json:"id"`
	SellerID        string         `json:"seller_id"`
	Seller          User           `gorm:"foreignKey:SellerID" json:"seller"`
	Name            string         `json:"name"`
	Description     string         `json:"description"`
	PricePerKg      float64        `json:"price_per_kg"`
	AvailableQty    float64        `json:"available_qty"`
	OriginAddressID *uint          `json:"origin_address_id"`
	OriginAddress   *Address       `gorm:"foreignKey:OriginAddressID" json:"origin_address"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
}

// Cart - Keranjang belanja
type Cart struct {
	ID        string     `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	UserID    string     `gorm:"uniqueIndex" json:"user_id"`
	Items     []CartItem `gorm:"foreignKey:CartID" json:"items"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type CartItem struct {
	ID        uint    `gorm:"primaryKey" json:"id"`
	CartID    string  `json:"cart_id"`
	ProductID uint    `json:"product_id"`
	Product   Product `gorm:"foreignKey:ProductID" json:"product"`
	Quantity  float64 `json:"quantity"`
}

// VehicleType - Master data kendaraan
type VehicleType struct {
	Code        string  `gorm:"primaryKey" json:"code"` // MOTOR, PICKUP, TRUCK
	Name        string  `json:"name"`
	MaxCapacity float64 `json:"max_capacity"` // Kg
	BaseFare    float64 `json:"base_fare"`
	RatePerKM   float64 `json:"rate_per_km"`
	RatePerKG   float64 `json:"rate_per_kg"`
}

// PoolGroup - Grup order yang digabung (Dynamic Pooling)
type PoolGroup struct {
	ID           string    `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	VehicleType  string    `json:"vehicle_type"`
	Status       string    `json:"status"` // FORMING, CONFIRMED, IN_TRANSIT, COMPLETED
	TotalWeight  float64   `json:"total_weight"`
	TotalDistance float64  `json:"total_distance"`
	BaseCost     float64   `json:"base_cost"` // Total biaya trip
	
	// Optimized Route (JSON array of waypoints)
	OptimizedRoute string  `gorm:"type:jsonb" json:"optimized_route"`
	
	Orders       []Order   `gorm:"foreignKey:PoolGroupID" json:"orders"`
	
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Order - Transaksi utama
type Order struct {
	ID         string  `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	UserID     string  `json:"user_id"`
	User       User    `gorm:"foreignKey:UserID" json:"user"`
	SellerID   string  `json:"seller_id"`
	Seller     User    `gorm:"foreignKey:SellerID" json:"seller"`
	
	// Addresses (Snapshot as JSON)
	PickupAddressJSON string `gorm:"type:jsonb" json:"pickup_address_json"`
	DestAddressJSON   string `gorm:"type:jsonb" json:"dest_address_json"`
	PickupLat         float64 `json:"pickup_lat"`
	PickupLong        float64 `json:"pickup_long"`
	DestLat           float64 `json:"dest_lat"`
	DestLong          float64 `json:"dest_long"`
	
	// Pool Information
	PoolGroupID    *string    `json:"pool_group_id"`
	PoolGroup      *PoolGroup `gorm:"foreignKey:PoolGroupID" json:"pool_group"`
	ServiceType    string     `json:"service_type"` // SOLO or POOL
	
	Status         string     `json:"status"`
	
	// Items
	Items          []OrderItem `gorm:"foreignKey:OrderID" json:"items"`
	Packages       []Package   `gorm:"foreignKey:OrderID" json:"packages"`
	
	// Weight & Pricing
	TotalWeight    float64 `json:"total_weight"`
	TotalVolume    float64 `json:"total_volume"`
	ItemsTotal     float64 `json:"items_total"`
	ShippingCost   float64 `json:"shipping_cost"`    // Final shipping price
	EstimatedShippingMin float64 `json:"estimated_shipping_min"` // Harga pool (best case)
	EstimatedShippingMax float64 `json:"estimated_shipping_max"` // Harga solo (worst case)
	AppFee         float64 `json:"app_fee"`
	GrandTotal     float64 `json:"grand_total"`
	
	// Logistics
	LabelCode      string `json:"label_code"`
	DropSeq        int    `json:"drop_seq"`
	
	// Delivery Scheduling & Pool Timeout
	ExpectedDeliveryAt *time.Time `json:"expected_delivery_at"` // User's chosen delivery date
	PoolCutoffAt       *time.Time `json:"pool_cutoff_at"`       // ExpectedDeliveryAt - 24h
	
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type OrderItem struct {
	ID          uint    `gorm:"primaryKey" json:"id"`
	OrderID     string  `json:"order_id"`
	ProductID   uint    `json:"product_id"`
	ProductName string  `json:"product_name"`
	Quantity    float64 `json:"quantity"`
	Price       float64 `json:"price"`
	SubTotal    float64 `json:"sub_total"`
}

// Package - Keranjang fisik
type Package struct {
	ID           string  `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	OrderID      string  `json:"order_id"`
	SequenceCode string  `json:"sequence_code"` // A, B, C
	FullLabel    string  `json:"full_label"`    // JKT-05-A
	Weight       float64 `json:"weight"`
	IsScanned    bool    `json:"is_scanned"`
}

// Shipment - Perjalanan fisik kendaraan
type Shipment struct {
	ID           string     `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	DriverID     string     `json:"driver_id"`
	Driver       User       `gorm:"foreignKey:DriverID" json:"driver"`
	VehicleNo    string     `json:"vehicle_no"`
	VehicleType  string     `json:"vehicle_type"`
	PoolGroupID  *string    `json:"pool_group_id"`
	PoolGroup    *PoolGroup `gorm:"foreignKey:PoolGroupID" json:"pool_group"`
	Status       string     `json:"status"` // ASSIGNED, IN_TRANSIT, COMPLETED
	CurrentLat   float64    `json:"current_lat"`
	CurrentLong  float64    `json:"current_long"`
	StartedAt    *time.Time `json:"started_at"`
	CompletedAt  *time.Time `json:"completed_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// Wallet - Dompet digital
type Wallet struct {
	ID        string    `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	UserID    string    `gorm:"uniqueIndex" json:"user_id"`
	Balance   float64   `json:"balance"`
	UpdatedAt time.Time `json:"updated_at"`
}

type WalletTransaction struct {
	ID        string    `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	WalletID  string    `json:"wallet_id"`
	Type      string    `json:"type"` // TOP_UP, PAYMENT, REFUND
	Amount    float64   `json:"amount"`
	Reference string    `json:"reference"`
	CreatedAt time.Time `json:"created_at"`
}

// ============ DRIVER MARKETPLACE SYSTEM ============

// DriverRoute represents a route posted by driver
type DriverRoute struct {
	ID               string                `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	DriverID         string                `json:"driver_id"`
	Driver           User                  `gorm:"foreignKey:DriverID" json:"driver,omitempty"`
	VehicleType      string                `json:"vehicle_type"` // MOTOR, PICKUP, TRUCK
	MaxCapacityKg    float64               `json:"max_capacity_kg"`
	CurrentLoadKg    float64               `gorm:"default:0" json:"current_load_kg"`
	AvailableKg      float64               `gorm:"-" json:"available_kg"` // Calculated: MaxCapacity - CurrentLoad
	OriginLat        float64               `json:"origin_lat"`
	OriginLong       float64               `json:"origin_long"`
	OriginAddress    string                `json:"origin_address"`
	DestLat          float64               `json:"dest_lat"`
	DestLong         float64               `json:"dest_long"`
	DestAddress      string                `json:"dest_address"`
	WaypointsJSON    string                `gorm:"type:text" json:"waypoints_json,omitempty"` // JSON array of intermediate points
	DepartureTime    time.Time             `json:"departure_time"`
	EstimatedArrival time.Time             `json:"estimated_arrival"`
	MinPricePerKg    float64               `json:"min_price_per_kg"`
	Status           string                `gorm:"default:'DRAFT'" json:"status"` // DRAFT, AVAILABLE, IN_TRANSIT, COMPLETED, CANCELLED
	Assignments      []RouteAssignment     `gorm:"foreignKey:DriverRouteID" json:"assignments,omitempty"`
	CreatedAt        time.Time             `json:"created_at"`
	UpdatedAt        time.Time             `json:"updated_at"`
	DeletedAt        gorm.DeletedAt        `gorm:"index" json:"-"`
}

// ShippingRequest represents a shipping request posted by buyer
type ShippingRequest struct {
	ID               string             `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	UserID           string             `json:"user_id"`
	User             User               `gorm:"foreignKey:UserID" json:"user,omitempty"`
	PickupLat        float64            `json:"pickup_lat"`
	PickupLong       float64            `json:"pickup_long"`
	PickupAddress    string             `json:"pickup_address"`
	DestLat          float64            `json:"dest_lat"`
	DestLong         float64            `json:"dest_long"`
	DestAddress      string             `json:"dest_address"`
	WeightKg         float64            `json:"weight_kg"`
	MaxBudget        float64            `json:"max_budget"`
	PickupTimeStart  time.Time          `json:"pickup_time_start"`
	PickupTimeEnd    time.Time          `json:"pickup_time_end"`
	ExpectedDelivery time.Time          `json:"expected_delivery"`
	FlexibleRoute    bool               `gorm:"default:true" json:"flexible_route"` // Willing to consolidate
	Status           string             `gorm:"default:'OPEN'" json:"status"` // OPEN, MATCHED, ACCEPTED, IN_TRANSIT, DELIVERED, CANCELLED
	MatchedRouteID   *string            `json:"matched_route_id,omitempty"`
	MatchedRoute     *DriverRoute       `gorm:"foreignKey:MatchedRouteID" json:"matched_route,omitempty"`
	CreatedAt        time.Time          `json:"created_at"`
	UpdatedAt        time.Time          `json:"updated_at"`
	DeletedAt        gorm.DeletedAt     `gorm:"index" json:"-"`
}

// RouteAssignment represents accepted matching between driver route and shipping request
type RouteAssignment struct {
	ID                  uint             `gorm:"primaryKey" json:"id"`
	DriverRouteID       string           `json:"driver_route_id"`
	DriverRoute         DriverRoute      `gorm:"foreignKey:DriverRouteID" json:"driver_route,omitempty"`
	ShippingRequestID   string           `json:"shipping_request_id"`
	ShippingRequest     ShippingRequest  `gorm:"foreignKey:ShippingRequestID" json:"shipping_request,omitempty"`
	SequenceNumber      int              `json:"sequence_number"` // Pickup order (1st, 2nd, etc)
	AllocatedWeight     float64          `json:"allocated_weight"`
	AgreedPrice         float64          `json:"agreed_price"`
	ActualPickupTime    *time.Time       `json:"actual_pickup_time,omitempty"`
	ActualDeliveryTime  *time.Time       `json:"actual_delivery_time,omitempty"`
	Status              string           `gorm:"default:'PENDING'" json:"status"` // PENDING, CONFIRMED, PICKED_UP, DELIVERED, CANCELLED
	CreatedAt           time.Time        `json:"created_at"`
	UpdatedAt           time.Time        `json:"updated_at"`
}

// Driver marketplace statuses
const (
	// DriverRoute status
	RouteStatusDraft      = "DRAFT"
	RouteStatusAvailable  = "AVAILABLE"
	RouteStatusInTransit  = "IN_TRANSIT"
	RouteStatusCompleted  = "COMPLETED"
	RouteStatusCancelled  = "CANCELLED"

	// ShippingRequest status
	RequestStatusOpen       = "OPEN"
	RequestStatusMatched    = "MATCHED"
	RequestStatusAccepted   = "ACCEPTED"
	RequestStatusInTransit  = "IN_TRANSIT"
	RequestStatusDelivered  = "DELIVERED"
	RequestStatusCancelled  = "CANCELLED"

	// RouteAssignment status
	AssignmentStatusPending   = "PENDING"
	AssignmentStatusConfirmed = "CONFIRMED"
	AssignmentStatusPickedUp  = "PICKED_UP"
	AssignmentStatusDelivered = "DELIVERED"
	AssignmentStatusCancelled = "CANCELLED"
)
