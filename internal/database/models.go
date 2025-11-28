package database

import (
	"log"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ---------------------------
// Admin Users
// ---------------------------
type AdminUser struct {
	ID           uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	Name         string    `gorm:"type:varchar(100);not null"`
	Email        string    `gorm:"type:varchar(150);uniqueIndex;not null"`
	PasswordHash string    `gorm:"type:text;not null"`
	Role         string    `gorm:"type:varchar(50);default:'admin'"`
	CreatedAt    time.Time `gorm:"autoCreateTime"`
	UpdatedAt    time.Time `gorm:"autoUpdateTime"`
}

// ---------------------------
// Hero Banner
// ---------------------------
type HeroBanner struct {
	ID        uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	Title     string    `gorm:"type:varchar(255);not null"`
	Subtitle  string    `gorm:"type:text"`
	ImageURL  string    `gorm:"type:text"`
	CTA       string    `gorm:"column:cta_text;type:varchar(100)"`
	CTALink   string    `gorm:"column:cta_link;type:text"`
	IsActive  bool      `gorm:"default:true"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
}

// ---------------------------
// Pricing Packages
// ---------------------------
type PricingPackage struct {
	ID          uuid.UUID        `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	Title       string           `gorm:"type:varchar(100);not null"`
	Price       int64            `gorm:"not null"` // store in smallest currency unit if needed
	Description string           `gorm:"type:text"`
	Badge       string           `gorm:"type:varchar(100)"`
	IsActive    bool             `gorm:"default:true"`
	Features    []PricingFeature `gorm:"foreignKey:PackageID;constraint:OnDelete:CASCADE"`
	CreatedAt   time.Time        `gorm:"autoCreateTime"`
	UpdatedAt   time.Time        `gorm:"autoUpdateTime"`
}

type PricingFeature struct {
	ID        uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	PackageID uuid.UUID `gorm:"type:uuid;not null;index"`
	Feature   string    `gorm:"type:text;not null"`
}

// ---------------------------
// Team Members & Portfolio
// ---------------------------
type TeamMember struct {
	ID        uuid.UUID       `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	Name      string          `gorm:"type:varchar(100);not null"`
	Slug      string          `gorm:"type:varchar(100);uniqueIndex;not null"`
	Role      string          `gorm:"type:varchar(100);not null"`
	Division  string          `gorm:"type:varchar(100)"`
	AvatarURL string          `gorm:"type:text"`
	Bio       string          `gorm:"type:text"`
	Portfolio []TeamPortfolio `gorm:"foreignKey:MemberID;constraint:OnDelete:CASCADE"`
	CreatedAt time.Time       `gorm:"autoCreateTime"`
	UpdatedAt time.Time       `gorm:"autoUpdateTime"`
}

type TeamPortfolio struct {
	ID          uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	MemberID    uuid.UUID `gorm:"type:uuid;not null;index"`
	Title       string    `gorm:"type:varchar(150);not null"`
	Description string    `gorm:"type:text"`
	ProjectURL  string    `gorm:"type:text"`
	ImageURL    string    `gorm:"type:text"`
	CreatedAt   time.Time `gorm:"autoCreateTime"`
}

// ---------------------------
// Projects (Company Work Showcase)
// ---------------------------
type Project struct {
	ID         uuid.UUID      `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	Title      string         `gorm:"type:varchar(150);not null"`
	Slug       string         `gorm:"type:varchar(150);uniqueIndex;not null"`
	ShortDesc  string         `gorm:"column:short_description;type:text"`
	LongDesc   string         `gorm:"column:long_description;type:text"`
	Industry   string         `gorm:"type:varchar(100)"`
	WebsiteURL string         `gorm:"type:text"`
	IsFeatured bool           `gorm:"default:false"`
	Images     []ProjectImage `gorm:"foreignKey:ProjectID;constraint:OnDelete:CASCADE"`
	TechStack  []ProjectTech  `gorm:"foreignKey:ProjectID;constraint:OnDelete:CASCADE"`
	CreatedAt  time.Time      `gorm:"autoCreateTime"`
	UpdatedAt  time.Time      `gorm:"autoUpdateTime"`
}

type ProjectImage struct {
	ID        uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	ProjectID uuid.UUID `gorm:"type:uuid;not null;index"`
	ImageURL  string    `gorm:"type:text;not null"`
}

type ProjectTech struct {
	ID        uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	ProjectID uuid.UUID `gorm:"type:uuid;not null;index"`
	Tech      string    `gorm:"type:varchar(50);not null"`
}

// ---------------------------
// Blog Articles
// ---------------------------
type BlogArticle struct {
	ID        uuid.UUID   `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	Title     string      `gorm:"type:varchar(200);not null"`
	Slug      string      `gorm:"type:varchar(200);uniqueIndex;not null"`
	Content   string      `gorm:"type:text"`
	BannerURL string      `gorm:"type:text"`
	AuthorID  *uuid.UUID  `gorm:"type:uuid;index"`
	Author    *TeamMember `gorm:"foreignKey:AuthorID"`
	CreatedAt time.Time   `gorm:"autoCreateTime"`
	UpdatedAt time.Time   `gorm:"autoUpdateTime"`
}

// ---------------------------
// Testimonials
// ---------------------------
type Testimonial struct {
	ID         uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	ClientName string    `gorm:"type:varchar(150)"`
	Company    string    `gorm:"type:varchar(150)"`
	PhotoURL   string    `gorm:"type:text"`
	Message    string    `gorm:"type:text"`
	Rating     int       `gorm:"type:int;check:rating >= 1 AND rating <= 5"`
	IsFeatured bool      `gorm:"default:false"`
	CreatedAt  time.Time `gorm:"autoCreateTime"`
}

// ---------------------------
// Client Logos
// ---------------------------
type ClientLogo struct {
	ID          uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	CompanyName string    `gorm:"type:varchar(150)"`
	LogoURL     string    `gorm:"type:text;not null"`
	CreatedAt   time.Time `gorm:"autoCreateTime"`
}

// ---------------------------
// FAQ
// ---------------------------
type FAQ struct {
	ID        uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	Question  string    `gorm:"type:text;not null"`
	Answer    string    `gorm:"type:text;not null"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
}

// ---------------------------
// Contact Messages
// ---------------------------
type ContactMessage struct {
	ID        uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	Name      string    `gorm:"type:varchar(150);not null"`
	Email     string    `gorm:"type:varchar(150);not null"`
	Message   string    `gorm:"type:text;not null"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
}

// ---------------------------
// Leads
// ---------------------------
type Lead struct {
	ID        uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	Name      string    `gorm:"type:varchar(150)"`
	Email     string    `gorm:"type:varchar(150)"`
	Phone     string    `gorm:"type:varchar(50)"`
	Interest  string    `gorm:"type:varchar(150)"`
	Message   string    `gorm:"type:text"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
}

// ---------------------------
// Newsletter Subscribers
// ---------------------------
type NewsletterSubscriber struct {
	ID        uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	Email     string    `gorm:"type:varchar(150);uniqueIndex;not null"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
}

// ---------------------------
// Migration helper
// ---------------------------
func Migrate(db *gorm.DB) {
	// Ensure uuid-ossp extension (Postgres) exists
	if err := db.Exec("CREATE EXTENSION IF NOT EXISTS \"uuid-ossp\";").Error; err != nil {
		log.Println("warning: failed to create uuid-ossp extension (maybe already exists):", err)
	}

	// AutoMigrate all models
	err := db.AutoMigrate(
		&AdminUser{},
		&HeroBanner{},
		&PricingPackage{},
		&PricingFeature{},
		&TeamMember{},
		&TeamPortfolio{},
		&Project{},
		&ProjectImage{},
		&ProjectTech{},
		&BlogArticle{},
		&Testimonial{},
		&ClientLogo{},
		&FAQ{},
		&ContactMessage{},
		&Lead{},
		&NewsletterSubscriber{},
	)
	if err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}

	log.Println("✅ Database migrated successfully")
}
