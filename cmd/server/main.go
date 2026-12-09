package main

import (
	"errors"
	"fmt"
	"log"
	"net/http"

	"medcon/internal/api"
	"medcon/internal/config"
	"medcon/internal/db"
	"medcon/internal/repository"
	"medcon/internal/service"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg := config.Load()

	mongoClient, err := db.NewMongoClient(cfg.MongoURI, cfg.MongoDB)
	if err != nil {
		return fmt.Errorf("connect to MongoDB: %w", err)
	}
	defer func() {
		if err := mongoClient.Close(); err != nil {
			log.Printf("close MongoDB connection: %v", err)
		}
	}()

	server := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: newRouter(newHandler(cfg, mongoClient), cfg),
	}

	log.Printf("[server] listening on :%s", cfg.Port)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("server failed: %w", err)
	}
	return nil
}

func newHandler(cfg *config.Config, mongoClient *db.MongoClient) *api.Handler {
	userRepo := repository.NewUserRepository(mongoClient)
	postRepo := repository.NewPostRepository(mongoClient)
	commentRepo := repository.NewCommentRepository(mongoClient)
	bookingRepo := repository.NewBookingRepository(mongoClient)
	matchRepo := repository.NewMatchRepository(mongoClient)
	chatRepo := repository.NewChatRepository(mongoClient)
	ambulanceRepo := repository.NewAmbulanceRepository(mongoClient)
	vitalsRepo := repository.NewVitalsRepository(mongoClient)
	medicalRecordRepo := repository.NewMedicalRecordRepository(mongoClient)
	labOrderRepo := repository.NewLabOrderRepository(mongoClient)
	prescriptionRepo := repository.NewPrescriptionRepository(mongoClient)

	emailService := service.NewEmailService(cfg)
	tokenStore := service.NewPasswordResetTokenStore()
	authService := service.NewAuthService(userRepo, cfg.JWTSecret, cfg.JWTExpiryHours, emailService, tokenStore)

	userService := service.NewUserService(userRepo, nil)
	postService := service.NewPostService(postRepo, userRepo)
	commentService := service.NewCommentService(commentRepo, postRepo, userRepo)
	chatService := service.NewChatService(chatRepo, userRepo)
	bookingService := service.NewBookingService(bookingRepo, userRepo, chatRepo)
	matchService := service.NewMatchService(matchRepo, userRepo, bookingService, chatService, emailService)
	userService.SetMatchService(matchService)

	ambulanceService := service.NewAmbulanceService(ambulanceRepo, userRepo)
	vitalsService := service.NewVitalsService(vitalsRepo, userRepo)
	medicalRecordService := service.NewMedicalRecordService(medicalRecordRepo, userRepo)
	labOrderService := service.NewLabOrderService(labOrderRepo, userRepo)
	prescriptionService := service.NewPrescriptionService(prescriptionRepo, userRepo)
	adminService := service.NewAdminService(userRepo, postRepo, commentRepo, bookingRepo, matchRepo, ambulanceRepo)

	return &api.Handler{
		AuthService:          authService,
		UserService:          userService,
		PostService:          postService,
		CommentService:       commentService,
		BookingService:       bookingService,
		MatchService:         matchService,
		ChatService:          chatService,
		AmbulanceService:     ambulanceService,
		VitalsService:        vitalsService,
		AdminService:         adminService,
		MedicalRecordService: medicalRecordService,
		LabOrderService:      labOrderService,
		PrescriptionService:  prescriptionService,
		JWTSecret:            cfg.JWTSecret,
	}
}
