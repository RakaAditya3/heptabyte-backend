package module

import (
	"novalux-backend/internal/module/auth"
	"novalux-backend/internal/module/blog"
	"novalux-backend/internal/module/client_logo"
	"novalux-backend/internal/module/contact"
	"novalux-backend/internal/module/faq"
	"novalux-backend/internal/module/hero"
	"novalux-backend/internal/module/leads"
	"novalux-backend/internal/module/newsletter"
	"novalux-backend/internal/module/pricing"
	"novalux-backend/internal/module/project"
	"novalux-backend/internal/module/team"
	team_portfolio "novalux-backend/internal/module/team-portofolio"
	"novalux-backend/internal/module/testimonial"
	"novalux-backend/internal/module/upload"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine) {
	api := r.Group("/api")
	{
		hero.RegisterRoutes(api)
		pricing.RegisterRoutes(api)
		team.RegisterRoutes(api)
		team_portfolio.RegisterRoutes(api)
		project.RegisterRoutes(api)
		testimonial.RegisterRoutes(api)
		client_logo.RegisterRoutes(api)
		faq.RegisterRoutes(api)
		blog.RegisterRoutes(api)
		contact.RegisterRoutes(api)
		leads.RegisterRoutes(api)
		newsletter.RegisterRoutes(api)
		auth.RegisterRoutes(api)
		upload.RegisterRoutes(api)
	}
}
