package main

import (
	"choir-web/internal/config"
	"choir-web/internal/handlers"
	"choir-web/internal/middleware"
	"choir-web/internal/shared"
	"fmt"
	"log"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize custom Supabase clients
	supabaseClient := shared.NewSupabaseClient(cfg.SupabaseURL, cfg.SupabaseServiceKey)
	supabaseAuth := shared.NewSupabaseAuth(cfg.SupabaseURL, cfg.SupabaseServiceKey)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(supabaseClient, supabaseAuth, cfg)
	articleHandler := handlers.NewArticleHandler(supabaseClient)
	eventHandler := handlers.NewEventHandler(supabaseClient)
	memberHandler := handlers.NewMemberHandler(supabaseClient)
	auditionHandler := handlers.NewAuditionHandler(supabaseClient, supabaseAuth, cfg)
	galleryHandler := handlers.NewGalleryHandler(supabaseClient)
	learningHubHandler := handlers.NewLearningHubHandler(supabaseClient)
	attendanceHandler := handlers.NewAttendanceHandler(supabaseClient)
	paymentHandler := handlers.NewPaymentHandler(supabaseClient)
	faqHandler := handlers.NewFAQHandler(supabaseClient)
	orgInfoHandler := handlers.NewOrgInfoHandler(supabaseClient)

	// Initialize router
	router := gin.Default()

	// Configure CORS
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// API Routes
	api := router.Group("/api")
	{
		// Public Routes
		api.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{"status": "ok", "message": "Choir Web API is running"})
		})

		// Auth Routes
		auth := api.Group("/auth")
		{
			auth.POST("/login", authHandler.Login)
			auth.POST("/register", authHandler.Register)
			auth.POST("/validate-token", authHandler.ValidateToken)
			auth.GET("/me", middleware.AuthMiddleware(cfg), authHandler.GetCurrentUser)
			auth.POST("/logout", authHandler.Logout)
		}

		// Public Article Routes
		articles := api.Group("/articles")
		{
			articles.GET("", articleHandler.GetArticles)
			articles.GET("/:slug", articleHandler.GetArticle)
			articles.GET("/categories", articleHandler.GetCategories)
		}

		// Public Event Routes
		events := api.Group("/events")
		{
			events.GET("", eventHandler.GetEvents)
			events.GET("/upcoming", eventHandler.GetUpcomingEvent)
			events.GET("/audition", eventHandler.GetAuditionInfo)
			events.GET("/:id", eventHandler.GetEvent)
		}

		// Public Gallery Routes
		gallery := api.Group("/gallery")
		{
			gallery.GET("", galleryHandler.GetGallery)
		}

		// Public FAQ Routes
		faqs := api.Group("/faqs")
		{
			faqs.GET("", faqHandler.GetFAQs)
		}

		// Public Org Info Routes
		org := api.Group("/org")
		{
			org.GET("/info", orgInfoHandler.GetOrgInfo)
		}

		// Audition - Public passed candidates
		api.GET("/audition/results", auditionHandler.GetPassedCandidates)

		// Member Routes (requires authentication)
		members := api.Group("/members")
		members.Use(middleware.AuthMiddleware(cfg))
		{
			members.GET("/profile", memberHandler.GetProfile)
			members.PUT("/profile", memberHandler.UpdateProfile)
			members.GET("/activity", memberHandler.GetMemberActivity)
		}

		// Learning Hub Routes (member only)
		learningHub := api.Group("/learning")
		learningHub.Use(middleware.AuthMiddleware(cfg))
		{
			learningHub.GET("/partitures", learningHubHandler.GetPartitures)
			learningHub.GET("/audios", learningHubHandler.GetPracticeAudios)
		}

		// Attendance Routes
		attendance := api.Group("/attendance")
		attendance.Use(middleware.AuthMiddleware(cfg))
		{
			attendance.POST("", attendanceHandler.RecordAttendance)
			attendance.GET("", attendanceHandler.GetAttendance)
		}

		// Payment Routes
		payments := api.Group("/payments")
		payments.Use(middleware.AuthMiddleware(cfg))
		{
			payments.GET("/my", paymentHandler.GetMyPayments)
		}

		// Admin Routes
		admin := api.Group("/admin")
		admin.Use(middleware.AuthMiddleware(cfg))
		admin.Use(func(c *gin.Context) {
			if !middleware.IsAdmin(c) {
				c.JSON(403, gin.H{"error": "Admin access required"})
				c.Abort()
				return
			}
			c.Next()
		})
		{
			// Dashboard
			admin.GET("/dashboard", orgInfoHandler.GetDashboardStats)

			// Articles
			admin.POST("/articles", articleHandler.CreateArticle)
			admin.PUT("/articles/:id", articleHandler.UpdateArticle)
			admin.DELETE("/articles/:id", articleHandler.DeleteArticle)

			// Events
			admin.POST("/events", eventHandler.CreateEvent)
			admin.PUT("/events/:id", eventHandler.UpdateEvent)
			admin.DELETE("/events/:id", eventHandler.DeleteEvent)

			// Members
			admin.GET("/members", memberHandler.GetAllMembers)
			admin.GET("/members/:id", memberHandler.GetMemberByID)
			admin.PUT("/members/:id/role", memberHandler.UpdateMemberRole)
			admin.PUT("/members/:id/deactivate", memberHandler.DeactivateMember)

			// Audition & Tokens
			admin.GET("/candidates", auditionHandler.GetCandidates)
			admin.POST("/candidates", auditionHandler.CreateCandidate)
			admin.PUT("/candidates/:id/status", auditionHandler.UpdateCandidateStatus)
			admin.DELETE("/candidates/:id", auditionHandler.DeleteCandidate)
			admin.POST("/tokens/generate", auditionHandler.GenerateToken)
			admin.GET("/tokens", auditionHandler.GetTokenStatus)

			// Gallery
			admin.POST("/gallery", galleryHandler.CreateGallery)
			admin.DELETE("/gallery/:id", galleryHandler.DeleteGallery)

			// Learning Hub
			admin.POST("/partitures", learningHubHandler.CreatePartiture)
			admin.DELETE("/partitures/:id", learningHubHandler.DeletePartiture)
			admin.POST("/audios", learningHubHandler.CreatePracticeAudio)
			admin.DELETE("/audios/:id", learningHubHandler.DeletePracticeAudio)

			// Attendance
			admin.GET("/attendance", attendanceHandler.GetAllAttendance)

			// Payments
			admin.GET("/payments", paymentHandler.GetAllPayments)
			admin.POST("/payments", paymentHandler.RecordPayment)
			admin.PUT("/payments/:id/status", paymentHandler.UpdatePaymentStatus)

			// FAQs
			admin.GET("/faqs", faqHandler.GetAllFAQs)
			admin.POST("/faqs", faqHandler.CreateFAQ)
			admin.PUT("/faqs/:id", faqHandler.UpdateFAQ)
			admin.DELETE("/faqs/:id", faqHandler.DeleteFAQ)

			// Org Info
			admin.PUT("/org/info", orgInfoHandler.UpdateOrgInfo)
		}
	}

	// Serve static files
	router.Static("/static", "./static")

	// Serve HTML templates
	router.LoadHTMLGlob("templates/**/*")

	// Frontend Routes (HTML Pages)
	{
		// Public Pages
		router.GET("/", func(c *gin.Context) {
			c.HTML(200, "index.html", gin.H{
				"title": "Home",
			})
		})

		router.GET("/media", func(c *gin.Context) {
			c.HTML(200, "media.html", gin.H{
				"title": "Media",
			})
		})

		router.GET("/media/:slug", func(c *gin.Context) {
			c.HTML(200, "article.html", gin.H{
				"title": "Article",
			})
		})

		router.GET("/gallery", func(c *gin.Context) {
			c.HTML(200, "gallery.html", gin.H{
				"title": "Galeri",
			})
		})

		router.GET("/schedule", func(c *gin.Context) {
			c.HTML(200, "schedule.html", gin.H{
				"title": "Jadwal",
			})
		})

		router.GET("/audition", func(c *gin.Context) {
			c.HTML(200, "audition.html", gin.H{
				"title": "Audisi",
			})
		})

		router.GET("/about", func(c *gin.Context) {
			c.HTML(200, "about.html", gin.H{
				"title": "Tentang Kami",
			})
		})

		router.GET("/faq", func(c *gin.Context) {
			c.HTML(200, "faq.html", gin.H{
				"title": "FAQ",
			})
		})

		router.GET("/login", func(c *gin.Context) {
			c.HTML(200, "login.html", gin.H{
				"title": "Login",
			})
		})

		router.GET("/activate", func(c *gin.Context) {
			c.HTML(200, "activate.html", gin.H{
				"title": "Aktivasi Akun",
			})
		})

		// Member Pages (protected)
		member := router.Group("/member")
		member.Use(func(c *gin.Context) {
			token := c.GetHeader("Authorization")
			if token == "" {
				c.Redirect(302, "/login")
				c.Abort()
				return
			}
			c.Next()
		})
		{
			member.GET("/", func(c *gin.Context) {
				c.HTML(200, "member/dashboard.html", gin.H{
					"title": "Dashboard Anggota",
				})
			})

			member.GET("/schedule", func(c *gin.Context) {
				c.HTML(200, "member/schedule.html", gin.H{
					"title": "Jadwal Latihan",
				})
			})

			member.GET("/learning", func(c *gin.Context) {
				c.HTML(200, "member/learning.html", gin.H{
					"title": "Learning Hub",
				})
			})

			member.GET("/attendance", func(c *gin.Context) {
				c.HTML(200, "member/attendance.html", gin.H{
					"title": "Absensi",
				})
			})

			member.GET("/kas", func(c *gin.Context) {
				c.HTML(200, "member/kas.html", gin.H{
					"title": "Kas",
				})
			})

			member.GET("/profile", func(c *gin.Context) {
				c.HTML(200, "member/profile.html", gin.H{
					"title": "Profil Saya",
				})
			})
		}

		// Admin Pages (protected - admin only)
		admin := router.Group("/admin")
		admin.Use(func(c *gin.Context) {
			token := c.GetHeader("Authorization")
			if token == "" {
				c.Redirect(302, "/login")
				c.Abort()
				return
			}
			c.Next()
		})
		{
			admin.GET("/", func(c *gin.Context) {
				c.HTML(200, "admin/dashboard.html", gin.H{
					"title": "Admin Dashboard",
				})
			})

			admin.GET("/members", func(c *gin.Context) {
				c.HTML(200, "admin/members.html", gin.H{
					"title": "Kelola Anggota",
				})
			})

			admin.GET("/audition", func(c *gin.Context) {
				c.HTML(200, "admin/audition.html", gin.H{
					"title": "Kelola Audisi",
				})
			})

			admin.GET("/content", func(c *gin.Context) {
				c.HTML(200, "admin/content.html", gin.H{
					"title": "Kelola Konten",
				})
			})

			admin.GET("/events", func(c *gin.Context) {
				c.HTML(200, "admin/events.html", gin.H{
					"title": "Kelola Jadwal",
				})
			})

			admin.GET("/learning", func(c *gin.Context) {
				c.HTML(200, "admin/learning.html", gin.H{
					"title": "Kelola Partitur",
				})
			})

			admin.GET("/finance", func(c *gin.Context) {
				c.HTML(200, "admin/finance.html", gin.H{
					"title": "Kelola Kas",
				})
			})
		}
	}

	// Start server
	addr := fmt.Sprintf(":%s", cfg.Port)
	log.Printf("Server starting on %s", addr)
	if err := router.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
