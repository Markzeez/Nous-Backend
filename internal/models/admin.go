package models

// AdminStatsResponse is a summary of platform-wide counts for the admin dashboard
type AdminStatsResponse struct {
	TotalUsers         int `json:"total_users"`
	TotalPatients      int `json:"total_patients"`
	TotalDoctors       int `json:"total_doctors"`
	TotalPharmacists   int `json:"total_pharmacists"`
	TotalNurses        int `json:"total_nurses"`
	TotalLabScientists int `json:"total_lab_scientists"`
	TotalAdmins        int `json:"total_admins"`
	TotalPosts         int `json:"total_posts"`
	TotalBookings      int `json:"total_bookings"`
	TotalAmbulance     int `json:"total_ambulance"`
}

// AdminUserUpdateRequest lets an admin edit another user's account
type AdminUserUpdateRequest struct {
	Name          string `json:"name,omitempty"`
	Role          string `json:"role,omitempty"`
	IsVerified    *bool  `json:"is_verified,omitempty"`
	IsAvailable   *bool  `json:"is_available,omitempty"`
	Specialty     string `json:"specialty,omitempty"`
	LicenseNumber string `json:"license_number,omitempty"`
}