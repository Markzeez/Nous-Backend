package api

import "medcon/internal/service"

// Handler holds references to every service used by the API layer.
type Handler struct {
	AuthService          *service.AuthService
	UserService          *service.UserService
	PostService          *service.PostService
	CommentService       *service.CommentService
	BookingService       *service.BookingService
	MatchService         *service.MatchService
	ChatService          *service.ChatService
	AmbulanceService     *service.AmbulanceService
	VitalsService        *service.VitalsService
	AdminService         *service.AdminService
	MedicalRecordService *service.MedicalRecordService
	LabOrderService      *service.LabOrderService
	PrescriptionService  *service.PrescriptionService
	JWTSecret            string
}