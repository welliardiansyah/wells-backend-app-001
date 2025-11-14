package entities

const (
	ParcelStatusCreated   = "CREATED"
	ParcelStatusInbound   = "INBOUND"
	ParcelStatusInTransit = "IN_TRANSIT"
	ParcelStatusDelivered = "DELIVERED"
	ParcelStatusReturned  = "RETURNED"
	ParcelStatusLost      = "LOST"
	ParcelStatusDamaged   = "DAMAGED"
)

const (
	ShipmentStatusPending   = "PENDING"
	ShipmentStatusInTransit = "IN_TRANSIT"
	ShipmentStatusCompleted = "COMPLETED"
	ShipmentStatusCancelled = "CANCELLED"
)

const (
	ScanTypeInbound  = "INBOUND"
	ScanTypeOutbound = "OUTBOUND"
	ScanTypeTransit  = "TRANSIT"
)

const (
	VehicleTypeMotor = "MOTOR"
	VehicleTypeVan   = "VAN"
	VehicleTypeTruck = "TRUCK"
)
