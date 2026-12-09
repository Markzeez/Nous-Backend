package main

import (
	"net/http"

	"medcon/internal/api"
	"medcon/internal/auth"
	"medcon/internal/config"
)

func newRouter(handler *api.Handler, cfg *config.Config) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler)
	registerRoutes(mux, handler, cfg.JWTSecret)
	return withCORS(cfg.FrontendURL, mux)
}

func healthHandler(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
}

func registerRoutes(mux *http.ServeMux, handler *api.Handler, jwtSecret string) {
	mux.HandleFunc("POST /api/auth/register", handler.Register)
	mux.HandleFunc("POST /api/auth/login", handler.Login)
	mux.HandleFunc("POST /api/auth/refresh", handler.RefreshToken)
	mux.HandleFunc("POST /api/auth/forgot-password", handler.RequestPasswordReset)
	mux.HandleFunc("POST /api/auth/reset-password", handler.ResetPassword)

	protected := auth.Middleware(jwtSecret)
	adminRole := auth.RequireRole(string(config.RoleAdmin))

	registerUserRoutes(mux, handler, protected)
	registerAdminRoutes(mux, handler, protected, adminRole)
	registerForumRoutes(mux, handler, protected)
	registerMatchingRoutes(mux, handler, protected)
	registerBookingRoutes(mux, handler, protected)
	registerChatRoutes(mux, handler, protected)
	registerAmbulanceRoutes(mux, handler, protected)
	registerVitalsRoutes(mux, handler, protected)
	registerMedicalRecordRoutes(mux, handler, protected)
	registerLabOrderRoutes(mux, handler, protected)
	registerPrescriptionRoutes(mux, handler, protected)
}

func registerUserRoutes(mux *http.ServeMux, handler *api.Handler, protected func(http.Handler) http.Handler) {
	mux.Handle("GET /api/me", protected(http.HandlerFunc(handler.Me)))
	mux.Handle("PATCH /api/me", protected(http.HandlerFunc(handler.UpdateProfile)))
}

func registerAdminRoutes(
	mux *http.ServeMux,
	handler *api.Handler,
	protected func(http.Handler) http.Handler,
	adminRole func(http.Handler) http.Handler,
) {
	mux.Handle("GET /api/admin/stats", protected(adminRole(http.HandlerFunc(handler.AdminStats))))
	mux.Handle("GET /api/admin/users", protected(adminRole(http.HandlerFunc(handler.AdminListUsers))))
	mux.Handle("GET /api/admin/users/{id}", protected(adminRole(http.HandlerFunc(handler.AdminGetUser))))
	mux.Handle("PATCH /api/admin/users/{id}", protected(adminRole(http.HandlerFunc(handler.AdminUpdateUser))))
	mux.Handle("DELETE /api/admin/users/{id}", protected(adminRole(http.HandlerFunc(handler.AdminDeleteUser))))
	mux.Handle("GET /api/admin/posts", protected(adminRole(http.HandlerFunc(handler.AdminListPosts))))
	mux.Handle("PATCH /api/admin/posts/{id}", protected(adminRole(http.HandlerFunc(handler.AdminUpdatePost))))
	mux.Handle("DELETE /api/admin/posts/{id}", protected(adminRole(http.HandlerFunc(handler.AdminDeletePost))))
}

func registerForumRoutes(mux *http.ServeMux, handler *api.Handler, protected func(http.Handler) http.Handler) {
	mux.Handle("POST /api/posts", protected(http.HandlerFunc(handler.CreatePost)))
	mux.Handle("GET /api/posts", protected(http.HandlerFunc(handler.ListPosts)))
	mux.Handle("GET /api/posts/{id}", protected(http.HandlerFunc(handler.GetPost)))
	mux.Handle("PATCH /api/posts/{id}", protected(http.HandlerFunc(handler.UpdatePost)))
	mux.Handle("DELETE /api/posts/{id}", protected(http.HandlerFunc(handler.DeletePost)))
	mux.Handle("POST /api/posts/{id}/comments", protected(http.HandlerFunc(handler.CreateComment)))
	mux.Handle("GET /api/posts/{id}/comments", protected(http.HandlerFunc(handler.ListComments)))
	mux.Handle("PATCH /api/comments/{id}/accept", protected(http.HandlerFunc(handler.AcceptComment)))
	mux.Handle("POST /api/posts/{id}/view", protected(http.HandlerFunc(handler.IncrementPostView)))
}

func registerMatchingRoutes(mux *http.ServeMux, handler *api.Handler, protected func(http.Handler) http.Handler) {
	mux.Handle("POST /api/match", protected(http.HandlerFunc(handler.CreateMatch)))
	mux.Handle("GET /api/professionals", protected(http.HandlerFunc(handler.ListProfessionals)))
}

func registerBookingRoutes(mux *http.ServeMux, handler *api.Handler, protected func(http.Handler) http.Handler) {
	mux.Handle("POST /api/bookings", protected(http.HandlerFunc(handler.CreateBooking)))
	mux.Handle("GET /api/bookings", protected(http.HandlerFunc(handler.ListBookings)))
	mux.Handle("PATCH /api/bookings", protected(http.HandlerFunc(handler.UpdateBooking)))
}

func registerChatRoutes(mux *http.ServeMux, handler *api.Handler, protected func(http.Handler) http.Handler) {
	mux.Handle("GET /api/rooms/{roomId}/messages", protected(http.HandlerFunc(handler.GetMessages)))
	mux.Handle("POST /api/rooms/{roomId}/messages", protected(http.HandlerFunc(handler.PostMessage)))
}

func registerAmbulanceRoutes(mux *http.ServeMux, handler *api.Handler, protected func(http.Handler) http.Handler) {
	mux.Handle("POST /api/ambulance", protected(http.HandlerFunc(handler.DispatchAmbulance)))
	mux.Handle("GET /api/ambulance", protected(http.HandlerFunc(handler.ListDispatches)))
	mux.Handle("PATCH /api/ambulance", protected(http.HandlerFunc(handler.UpdateDispatch)))
}

func registerVitalsRoutes(mux *http.ServeMux, handler *api.Handler, protected func(http.Handler) http.Handler) {
	mux.Handle("POST /api/vitals", protected(http.HandlerFunc(handler.CreateVitals)))
	mux.Handle("GET /api/vitals", protected(http.HandlerFunc(handler.ListVitals)))
	mux.Handle("GET /api/vitals/latest", protected(http.HandlerFunc(handler.GetLatestVitals)))
	mux.Handle("GET /api/vitals/{id}", protected(http.HandlerFunc(handler.GetVitals)))
	mux.Handle("PATCH /api/vitals/{id}", protected(http.HandlerFunc(handler.UpdateVitals)))
	mux.Handle("DELETE /api/vitals/{id}", protected(http.HandlerFunc(handler.DeleteVitals)))
}

func registerMedicalRecordRoutes(mux *http.ServeMux, handler *api.Handler, protected func(http.Handler) http.Handler) {
	mux.Handle("POST /api/medical-records", protected(http.HandlerFunc(handler.CreateMedicalRecord)))
	mux.Handle("GET /api/medical-records", protected(http.HandlerFunc(handler.ListMedicalRecords)))
	mux.Handle("GET /api/medical-records/{id}", protected(http.HandlerFunc(handler.GetMedicalRecord)))
	mux.Handle("PATCH /api/medical-records/{id}", protected(http.HandlerFunc(handler.UpdateMedicalRecord)))
	mux.Handle("DELETE /api/medical-records/{id}", protected(http.HandlerFunc(handler.DeleteMedicalRecord)))
	mux.Handle("POST /api/medical-records/{id}/share", protected(http.HandlerFunc(handler.ShareMedicalRecord)))
}

func registerLabOrderRoutes(mux *http.ServeMux, handler *api.Handler, protected func(http.Handler) http.Handler) {
	doctorOrAdmin := auth.RequireAnyRole(string(config.RoleDoctor), string(config.RoleAdmin))
	labScientistOrAdmin := auth.RequireAnyRole(string(config.RoleLabScientist), string(config.RoleAdmin))

	mux.Handle("POST /api/lab-orders", protected(doctorOrAdmin(http.HandlerFunc(handler.CreateLabOrder))))
	mux.Handle("GET /api/lab-orders", protected(http.HandlerFunc(handler.ListLabOrders)))
	mux.Handle("GET /api/lab-orders/{id}", protected(http.HandlerFunc(handler.GetLabOrder)))
	mux.Handle("PATCH /api/lab-orders/{id}/claim", protected(labScientistOrAdmin(http.HandlerFunc(handler.ClaimLabOrder))))
	mux.Handle("PATCH /api/lab-orders/{id}/result", protected(labScientistOrAdmin(http.HandlerFunc(handler.SubmitLabResult))))
	mux.Handle("PATCH /api/lab-orders/{id}/cancel", protected(http.HandlerFunc(handler.CancelLabOrder)))
}

func registerPrescriptionRoutes(mux *http.ServeMux, handler *api.Handler, protected func(http.Handler) http.Handler) {
	doctorOrAdmin := auth.RequireAnyRole(string(config.RoleDoctor), string(config.RoleAdmin))
	pharmacistOrAdmin := auth.RequireAnyRole(string(config.RolePharmacist), string(config.RoleAdmin))

	mux.Handle("POST /api/prescriptions", protected(doctorOrAdmin(http.HandlerFunc(handler.CreatePrescription))))
	mux.Handle("GET /api/prescriptions", protected(http.HandlerFunc(handler.ListPrescriptions)))
	mux.Handle("GET /api/prescriptions/{id}", protected(http.HandlerFunc(handler.GetPrescription)))
	mux.Handle("PATCH /api/prescriptions/{id}/claim", protected(pharmacistOrAdmin(http.HandlerFunc(handler.ClaimPrescription))))
	mux.Handle("PATCH /api/prescriptions/{id}/dispense", protected(pharmacistOrAdmin(http.HandlerFunc(handler.DispensePrescription))))
	mux.Handle("PATCH /api/prescriptions/{id}/cancel", protected(http.HandlerFunc(handler.CancelPrescription)))
}

func withCORS(frontendURL string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", frontendURL)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
