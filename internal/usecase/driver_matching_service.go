package usecase

import (
	"agritech-backend/internal/entity"
	"agritech-backend/internal/repository"
	"agritech-backend/pkg/utils"
	"errors"
	"math"

	"gorm.io/gorm"
)

type DriverMatchingService struct {
	db                *gorm.DB
	routeRepo         *repository.DriverRouteRepository
	requestRepo       *repository.ShippingRequestRepository
	assignmentRepo    *repository.RouteAssignmentRepository
	pricingService    *PricingService
}

func NewDriverMatchingService(db *gorm.DB) *DriverMatchingService {
	return &DriverMatchingService{
		db:             db,
		routeRepo:      repository.NewDriverRouteRepository(db),
		requestRepo:    repository.NewShippingRequestRepository(db),
		assignmentRepo: repository.NewRouteAssignmentRepository(db),
		pricingService: NewPricingService(db),
	}
}

// RouteMatch represents a potential match between request and route
type RouteMatch struct {
	RouteID          string  `json:\"route_id\"`
	MatchScore       float64 `json:\"match_score\"` // 0-100
	EstimatedPrice   float64 `json:\"estimated_price\"`
	DeviationKm      float64 `json:\"deviation_km\"`
	AvailableKg      float64 `json:\"available_kg\"`
	DriverName       string  `json:\"driver_name\"`
	VehicleType      string  `json:\"vehicle_type\"`
	DepartureTime    string  `json:\"departure_time\"`
	EstimatedArrival string  `json:\"estimated_arrival\"`
}

// FindMatchingRoutesForRequest finds driver routes that match a shipping request
func (s *DriverMatchingService) FindMatchingRoutesForRequest(requestID string) ([]RouteMatch, error) {
	// Get request
	request, err := s.requestRepo.FindByID(requestID)
	if err != nil {
		return nil, err
	}

	// Find routes in timeframe (±2 days)
	routes, err := s.routeRepo.FindAvailableRoutesByArea(
		request.PickupLat, request.PickupLong,
		request.DestLat, request.DestLong,
		50.0, // 50km radius
		request.PickupTimeStart.AddDate(0, 0, -2),
		request.PickupTimeEnd.AddDate(0, 0, 2),
	)
	if err != nil {
		return nil, err
	}

	var matches []RouteMatch
	for _, route := range routes {
		// Check capacity
		if route.AvailableKg < request.WeightKg {
			continue
		}

		// Calculate compatibility
		score, deviation := s.calculateRouteCompatibility(request, &route)
		if score < 40 { // Minimum 40% compatibility
			continue
		}

		// Estimate price
		price := s.calculatePrice(request.WeightKg, deviation, route.MinPricePerKg)
		if price > request.MaxBudget {
			continue
		}

		matches = append(matches, RouteMatch{
			RouteID:          route.ID,
			MatchScore:       score,
			EstimatedPrice:   price,
			DeviationKm:      deviation,
			AvailableKg:      route.AvailableKg,
			VehicleType:      route.VehicleType,
			DepartureTime:    route.DepartureTime.Format("2006-01-02 15:04"),
			EstimatedArrival: route.EstimatedArrival.Format("2006-01-02 15:04"),
		})
	}

	return matches, nil
}

// FindMatchingRequestsForRoute finds shipping requests that match a driver route
func (s *DriverMatchingService) FindMatchingRequestsForRoute(routeID string) ([]ShippingRequestMatch, error) {
	// Get route
	route, err := s.routeRepo.FindByID(routeID)
	if err != nil {
		return nil, err
	}

	// Find open requests near route
	requests, err := s.requestRepo.FindOpenRequestsByArea(
		route.OriginLat, route.OriginLong,
		route.DestLat, route.DestLong,
		50.0, // 50km radius
	)
	if err != nil {
		return nil, err
	}

	var matches []ShippingRequestMatch
	for _, req := range requests {
		// Check capacity
		if route.AvailableKg < req.WeightKg {
			continue
		}

		// Calculate compatibility
		score, deviation := s.calculateRouteCompatibility(&req, route)
		if score < 40 {
			continue
		}

		// Estimate price
		price := s.calculatePrice(req.WeightKg, deviation, route.MinPricePerKg)
		if price > req.MaxBudget {
			continue
		}

		matches = append(matches, ShippingRequestMatch{
			RequestID:       req.ID,
			MatchScore:      score,
			EstimatedPrice:  price,
			WeightKg:        req.WeightKg,
			MaxBudget:       req.MaxBudget,
			PickupAddress:   req.PickupAddress,
			DestAddress:     req.DestAddress,
			PickupTimeStart: req.PickupTimeStart.Format("2006-01-02 15:04"),
			PickupTimeEnd:   req.PickupTimeEnd.Format("2006-01-02 15:04"),
		})
	}

	return matches, nil
}

type ShippingRequestMatch struct {
	RequestID       string  `json:\"request_id\"`
	MatchScore      float64 `json:\"match_score\"`
	EstimatedPrice  float64 `json:\"estimated_price\"`
	WeightKg        float64 `json:\"weight_kg\"`
	MaxBudget       float64 `json:\"max_budget\"`
	PickupAddress   string  `json:\"pickup_address\"`
	DestAddress     string  `json:\"dest_address\"`
	PickupTimeStart string  `json:\"pickup_time_start\"`
	PickupTimeEnd   string  `json:\"pickup_time_end\"`
}

// calculateRouteCompatibility calculates compatibility between request and route
func (s *DriverMatchingService) calculateRouteCompatibility(
	request *entity.ShippingRequest,
	route *entity.DriverRoute,
) (score float64, deviationKm float64) {
	// Calculate distances
	pickupToOrigin := utils.Haversine(
		request.PickupLat, request.PickupLong,
		route.OriginLat, route.OriginLong,
	)
	destToRouteDest := utils.Haversine(
		request.DestLat, request.DestLong,
		route.DestLat, route.DestLong,
	)

	// Route deviation (how far off the direct route)
	directRouteKm := utils.Haversine(
		route.OriginLat, route.OriginLong,
		route.DestLat, route.DestLong,
	)
	totalDeviation := pickupToOrigin + destToRouteDest
	deviationKm = totalDeviation

	// Score factors
	var factors []float64

	// 1. Proximity score (40% weight)
	proximityScore := 100 - math.Min(totalDeviation/directRouteKm*100, 100)
	factors = append(factors, proximityScore*0.4)

	// 2. Capacity score (30% weight)
	capacityRatio := request.WeightKg / route.MaxCapacityKg
	capacityScore := 100.0
	if capacityRatio > 0.8 {
		capacityScore = 50 // Risky, near full capacity
	} else if capacityRatio > 0.5 {
		capacityScore = 80
	}
	factors = append(factors, capacityScore*0.3)

	// 3. Time compatibility (20% weight)
	timeScore := 100.0
	if request.PickupTimeStart.After(route.DepartureTime) || 
	   request.PickupTimeEnd.Before(route.DepartureTime) {
		timeScore = 50 // Not ideal timing
	}
	factors = append(factors, timeScore*0.2)

	// 4. Price compatibility (10% weight)
	estimatedPrice := s.calculatePrice(request.WeightKg, deviationKm, route.MinPricePerKg)
	priceScore := 100.0
	if estimatedPrice > request.MaxBudget {
		priceScore = 0 // Over budget
	} else if estimatedPrice > request.MaxBudget*0.8 {
		priceScore = 60 // Close to budget
	}
	factors = append(factors, priceScore*0.1)

	// Calculate total score
	score = 0
	for _, f := range factors {
		score += f
	}

	return score, deviationKm
}

// calculatePrice calculates price based on weight, deviation, and min price
func (s *DriverMatchingService) calculatePrice(weightKg, deviationKm, minPricePerKg float64) float64 {
	basePrice := weightKg * minPricePerKg
	
	// Add deviation cost (Rp 1000 per km deviation)
	deviationCost := deviationKm * 1000
	
	return basePrice + deviationCost
}

// AcceptRequest driver accepts a shipping request
func (s *DriverMatchingService) AcceptRequest(routeID, requestID, driverID string) error {
	// Verify driver owns route
	route, err := s.routeRepo.FindByID(routeID)
	if err != nil {
		return err
	}
	if route.DriverID != driverID {
		return errors.New("unauthorized: not your route")
	}

	// Get request
	request, err := s.requestRepo.FindByID(requestID)
	if err != nil {
		return err
	}

	// Check if still open
	if request.Status != entity.RequestStatusOpen {
		return errors.New("request is no longer available")
	}

	// Transaction: create assignment + update capacity + update status
	return s.db.Transaction(func(tx *gorm.DB) error {
		// Check capacity again (race condition prevention)
		hasCapacity, err := s.routeRepo.CheckCapacity(routeID, request.WeightKg)
		if err != nil || !hasCapacity {
			return errors.New("insufficient capacity")
		}

		// Get next sequence number
		seqNum, _ := s.assignmentRepo.GetNextSequenceNumber(routeID)

		// Calculate price
		_, deviation := s.calculateRouteCompatibility(request, route)
		price := s.calculatePrice(request.WeightKg, deviation, route.MinPricePerKg)

		// Create assignment
		assignment := &entity.RouteAssignment{
			DriverRouteID:     routeID,
			ShippingRequestID: requestID,
			SequenceNumber:    seqNum,
			AllocatedWeight:   request.WeightKg,
			AgreedPrice:       price,
			Status:            entity.AssignmentStatusConfirmed,
		}
		if err := s.assignmentRepo.Create(assignment, tx); err != nil {
			return err
		}

		// Update route capacity
		if err := s.routeRepo.UpdateCapacity(routeID, request.WeightKg, tx); err != nil {
			return err
		}

		// Update request status
		if err := s.requestRepo.AssignToRoute(requestID, routeID, tx); err != nil {
			return err
		}

		return nil
	})
}

// AcceptRoute buyer accepts a driver route
func (s *DriverMatchingService) AcceptRoute(requestID, routeID, userID string) error {
	// Verify user owns request
	request, err := s.requestRepo.FindByID(requestID)
	if err != nil {
		return err
	}
	if request.UserID != userID {
		return errors.New("unauthorized: not your request")
	}

	// Check if still open
	if request.Status != entity.RequestStatusOpen {
		return errors.New("request already assigned")
	}

	// Get route
	route, err := s.routeRepo.FindByID(routeID)
	if err != nil {
		return err
	}

	// Transaction
	return s.db.Transaction(func(tx *gorm.DB) error {
		// Check capacity
		hasCapacity, err := s.routeRepo.CheckCapacity(routeID, request.WeightKg)
		if err != nil || !hasCapacity {
			return errors.New("insufficient capacity")
		}

		// Get sequence number
		seqNum, _ := s.assignmentRepo.GetNextSequenceNumber(routeID)

		// Calculate price
		_, deviation := s.calculateRouteCompatibility(request, route)
		price := s.calculatePrice(request.WeightKg, deviation, route.MinPricePerKg)

		// Create assignment
		assignment := &entity.RouteAssignment{
			DriverRouteID:     routeID,
			ShippingRequestID: requestID,
			SequenceNumber:    seqNum,
			AllocatedWeight:   request.WeightKg,
			AgreedPrice:       price,
			Status:            entity.AssignmentStatusConfirmed,
		}
		if err := s.assignmentRepo.Create(assignment, tx); err != nil {
			return err
		}

		// Update capacity
		if err := s.routeRepo.UpdateCapacity(routeID, request.WeightKg, tx); err != nil {
			return err
		}

		// Update request
		if err := s.requestRepo.AssignToRoute(requestID, routeID, tx); err != nil {
			return err
		}

		return nil
	})
}
