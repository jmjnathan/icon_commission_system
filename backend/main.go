package main

import (
	"log"
	"os"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/nathanchristiawan02/icon-commission-system-backend/config"

	adminHandler "github.com/nathanchristiawan02/icon-commission-system-backend/internal/handler/admin"
	clientHandler "github.com/nathanchristiawan02/icon-commission-system-backend/internal/handler/client"
	masterHandler "github.com/nathanchristiawan02/icon-commission-system-backend/internal/handler/master"
	"github.com/nathanchristiawan02/icon-commission-system-backend/internal/router/auth"
	transaction "github.com/nathanchristiawan02/icon-commission-system-backend/internal/router/client"
	"github.com/nathanchristiawan02/icon-commission-system-backend/internal/router/commission"
	"github.com/nathanchristiawan02/icon-commission-system-backend/internal/router/master"

	"github.com/nathanchristiawan02/icon-commission-system-backend/internal/middleware"

	adminRepo "github.com/nathanchristiawan02/icon-commission-system-backend/internal/repository/admin"
	clientRepo "github.com/nathanchristiawan02/icon-commission-system-backend/internal/repository/client"
	masterRepo "github.com/nathanchristiawan02/icon-commission-system-backend/internal/repository/master"

	adminUsecase "github.com/nathanchristiawan02/icon-commission-system-backend/internal/usecase/admin"
	clientUsecase "github.com/nathanchristiawan02/icon-commission-system-backend/internal/usecase/client"
	masterUsecase "github.com/nathanchristiawan02/icon-commission-system-backend/internal/usecase/master"

	productHandlerPkg "github.com/nathanchristiawan02/icon-commission-system-backend/internal/handler/master/product"
	productRepoPkg "github.com/nathanchristiawan02/icon-commission-system-backend/internal/repository/master/product"
	productRouter "github.com/nathanchristiawan02/icon-commission-system-backend/internal/router/master/product"
	productUsecasePkg "github.com/nathanchristiawan02/icon-commission-system-backend/internal/usecase/master/product"

	commissionHandlerPkg "github.com/nathanchristiawan02/icon-commission-system-backend/internal/handler/commission"
	uploadHandler "github.com/nathanchristiawan02/icon-commission-system-backend/internal/handler/upload"
	commissionRepoPkg "github.com/nathanchristiawan02/icon-commission-system-backend/internal/repository/commission"
	commissionUsecasePkg "github.com/nathanchristiawan02/icon-commission-system-backend/internal/usecase/commission"

	cashoutHandlerPkg "github.com/nathanchristiawan02/icon-commission-system-backend/internal/handler/cashflow/cashout"
	cashoutRepoPkg "github.com/nathanchristiawan02/icon-commission-system-backend/internal/repository/cashflow/cashout"
	"github.com/nathanchristiawan02/icon-commission-system-backend/internal/router/cashflow/cashout"
	cashoutUsecasePkg "github.com/nathanchristiawan02/icon-commission-system-backend/internal/usecase/cashflow/cashout"

	withdrawalHandlerPkg "github.com/nathanchristiawan02/icon-commission-system-backend/internal/handler/cashflow/withdrawal"
	withdrawalRepoPkg "github.com/nathanchristiawan02/icon-commission-system-backend/internal/repository/cashflow/withdrawal"
	"github.com/nathanchristiawan02/icon-commission-system-backend/internal/router/cashflow/withdrawal"
	withdrawalUsecasePkg "github.com/nathanchristiawan02/icon-commission-system-backend/internal/usecase/cashflow/withdrawal"

	siteHandlerPkg "github.com/nathanchristiawan02/icon-commission-system-backend/internal/handler/site"
	siteRepoPkg "github.com/nathanchristiawan02/icon-commission-system-backend/internal/repository/site"
	siteRouter "github.com/nathanchristiawan02/icon-commission-system-backend/internal/router/site"
	siteUsecasePkg "github.com/nathanchristiawan02/icon-commission-system-backend/internal/usecase/site"

	orderRequestHandlerPkg "github.com/nathanchristiawan02/icon-commission-system-backend/internal/handler/orderrequest"
	orderRequestRepoPkg "github.com/nathanchristiawan02/icon-commission-system-backend/internal/repository/orderrequest"
	orderRequestRouter "github.com/nathanchristiawan02/icon-commission-system-backend/internal/router/orderrequest"
	orderRequestUsecasePkg "github.com/nathanchristiawan02/icon-commission-system-backend/internal/usecase/orderrequest"

	inventoryHandlerPkg "github.com/nathanchristiawan02/icon-commission-system-backend/internal/handler/inventory"
	inventoryRepoPkg "github.com/nathanchristiawan02/icon-commission-system-backend/internal/repository/inventory"
	inventoryRouter "github.com/nathanchristiawan02/icon-commission-system-backend/internal/router/inventory"
	inventoryUsecasePkg "github.com/nathanchristiawan02/icon-commission-system-backend/internal/usecase/inventory"

	purchaseOrderHandlerPkg "github.com/nathanchristiawan02/icon-commission-system-backend/internal/handler/purchasing/purchase-order"
	purchaseOrderRepoPkg "github.com/nathanchristiawan02/icon-commission-system-backend/internal/repository/purchasing/purchase-order"
	purchaseOrderRouter "github.com/nathanchristiawan02/icon-commission-system-backend/internal/router/purchasing/purchase-order"
	purchaseOrderUsecasePkg "github.com/nathanchristiawan02/icon-commission-system-backend/internal/usecase/purchasing/purchase-order"
	"gorm.io/gorm"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		panic("Gagal load file .env")
	}

	config.ConnectDatabase()

	// Auth
	adminRepository := adminRepo.NewAdminRepository(config.DB)
	authUC := adminUsecase.NewAuthUsecase(adminRepository)
	authH := adminHandler.NewAuthHandler(authUC)
	userH := adminHandler.NewUserHandler(adminUsecase.NewUserUsecase(adminRepository))

	// Master Size
	masterSizeRepository := masterRepo.NewMasterSizeRepository(config.DB)
	masterSizeUseCase := masterUsecase.NewMasterSizeUsecase(masterSizeRepository)
	masterSizeH := masterHandler.NewMasterSizeHandler(masterSizeUseCase)

	// Master Material
	masterMaterialRepository := masterRepo.NewMasterMaterialRepository(config.DB)
	masterMaterialUC := masterUsecase.NewMasterMaterialUsecase(masterMaterialRepository)
	masterMaterialH := masterHandler.NewMasterMaterialHandler(masterMaterialUC)

	// Master Saints
	masterSaintsRepository := masterRepo.NewMasterSaintsRepository(config.DB)
	masterSaintsUC := masterUsecase.NewMasterSaintsUsecase(masterSaintsRepository)
	masterSaintsH := masterHandler.NewMasterSaintsHandler(masterSaintsUC)

	// Master Style
	masterStyleRepository := masterRepo.NewMasterStyleRepository(config.DB)
	masterStyleUC := masterUsecase.NewMasterStyleUsecase(masterStyleRepository)
	masterStyleH := masterHandler.NewMasterStyleHandler(masterStyleUC)

	// Material Component
	materialComponentRepository :=
		masterRepo.NewMaterialComponentRepository(config.DB)

	materialComponentUseCase :=
		masterUsecase.NewMaterialComponentUsecase(
			materialComponentRepository,
		)

	materialComponentH :=
		masterHandler.NewMaterialComponentHandler(
			materialComponentUseCase,
		)

	materialComponentVariantRepository :=
		masterRepo.NewMaterialComponentVariantRepository(config.DB)

	productRepository := productRepoPkg.NewProductRepository(config.DB)

	materialComponentVariantUC :=
		masterUsecase.NewMaterialComponentVariantUsecase(
			materialComponentVariantRepository,
			productRepository,
		)

	materialComponentVariantH :=
		masterHandler.NewMaterialComponentVariantHandler(
			materialComponentVariantUC,
		)

	productUC := productUsecasePkg.NewProductUsecase(
		productRepository,
	)

	productH := productHandlerPkg.NewProductHandler(
		productUC,
	)

	// Client
	clientRepository := clientRepo.NewClientRepository(config.DB)
	clientUC := clientUsecase.NewClientUsecase(clientRepository)
	clientH := clientHandler.NewClientHandler(clientUC)

	// Commission
	commissionRepository := commissionRepoPkg.NewCommissionRepository(config.DB)
	commissionUC := commissionUsecasePkg.NewCommissionUsecase(
		commissionRepository,
		materialComponentVariantRepository,
		masterSizeRepository,
	)
	commissionH := commissionHandlerPkg.NewCommissionHandler(commissionUC)

	commissionItemMaterialRepository :=
		commissionRepoPkg.NewCommissionItemMaterialRepository(config.DB)

	commissionItemMaterialUseCase :=
		commissionUsecasePkg.NewCommissionItemMaterialUsecase(
			commissionItemMaterialRepository,
			commissionRepository,
			materialComponentVariantRepository,
		)

	commissionItemMaterialHandler :=
		commissionHandlerPkg.NewCommissionItemMaterialHandler(
			commissionItemMaterialUseCase,
		)

	// Cashout
	cashOutRepository := cashoutRepoPkg.NewCashOutRepository(config.DB)
	cashOutUC := cashoutUsecasePkg.NewCashOutUsecase(cashOutRepository)
	cashOutH := cashoutHandlerPkg.NewCashOutHandler(cashOutUC)

	// Penarikan laba owner
	withdrawalH := withdrawalHandlerPkg.NewWithdrawalHandler(
		withdrawalUsecasePkg.NewWithdrawalUsecase(
			withdrawalRepoPkg.NewWithdrawalRepository(config.DB),
		),
	)

	// Landing page
	siteRepository := siteRepoPkg.NewSiteRepository(config.DB)
	defaultSite, err := siteUsecasePkg.DefaultContent()
	if err != nil {
		log.Fatal("Isi awal landing page tidak valid: ", err)
	}
	if err := siteRepository.Seed(defaultSite); err != nil {
		log.Fatal("Gagal mengisi landing page: ", err)
	}
	siteH := siteHandlerPkg.NewSiteHandler(siteUsecasePkg.NewSiteUsecase(siteRepository))

	// Permintaan pesanan dari situs
	orderRequestH := orderRequestHandlerPkg.NewOrderRequestHandler(
		orderRequestUsecasePkg.NewOrderRequestUsecase(
			orderRequestRepoPkg.NewOrderRequestRepository(config.DB),
			func(tx *gorm.DB) commissionUsecasePkg.CommissionUsecase {
				return commissionUsecasePkg.NewCommissionUsecase(
					commissionRepoPkg.NewCommissionRepository(tx),
					masterRepo.NewMaterialComponentVariantRepository(tx),
					masterRepo.NewMasterSizeRepository(tx),
				)
			},
		),
	)

	// Purchase Order
	purchaseOrderRepository :=
		purchaseOrderRepoPkg.NewPurchaseOrderRepository(config.DB)

	purchaseOrderUC :=
		purchaseOrderUsecasePkg.NewPurchaseOrderUsecase(
			purchaseOrderRepository,
		)

	purchaseOrderH :=
		purchaseOrderHandlerPkg.NewPurchaseOrderHandler(
			purchaseOrderUC,
		)

	purchaseRequestH := purchaseOrderHandlerPkg.NewPurchaseRequestHandler(
		purchaseOrderUsecasePkg.NewPurchaseRequestUsecase(
			purchaseOrderRepoPkg.NewPurchaseRequestRepository(config.DB),
		),
	)

	// Inventory
	inventoryH := inventoryHandlerPkg.NewInventoryHandler(
		inventoryUsecasePkg.NewInventoryUsecase(
			inventoryRepoPkg.NewInventoryRepository(config.DB),
		),
	)

	r := gin.Default()

	// Alamat pengunjung dipakai membatasi login, jadi jangan percaya header
	// X-Forwarded-For yang bisa diisi siapa saja.
	if err := r.SetTrustedProxies(nil); err != nil {
		log.Fatal("Gagal mengatur proxy: ", err)
	}

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{envOr("FRONTEND_URL", "http://localhost:5173")},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	auth.RegisterAuthRoutes(r, authH)
	commission.RegisterPublicRoutes(r, commissionH)
	siteRouter.RegisterPublicRoutes(r, siteH)
	orderRequestRouter.RegisterPublicRoutes(r, orderRequestH)

	r.Static("/uploads", "./uploads")

	// Rute untuk semua akun yang sudah login, termasuk pelukis.
	protected := r.Group("/")
	protected.Use(middleware.JWTAuthMiddleware(adminRepository))
	{
		auth.RegisterMeRoute(protected, authH)
		commission.RegisterSharedRoutes(protected, commissionH)
		inventoryRouter.RegisterSharedRoutes(protected, inventoryH)
		protected.POST("/upload", uploadHandler.UploadFile)
	}

	// Hanya pelukis: admin memantau papan kerja tanpa mengubahnya.
	painterOnly := protected.Group("/")
	painterOnly.Use(middleware.RequirePainter())
	{
		commission.RegisterPainterRoutes(painterOnly, commissionH)
		purchaseOrderRouter.RegisterPainterRoutes(painterOnly, purchaseRequestH)
	}

	// Rute baru masuk ke sini, kecuali memang boleh dibuka pelukis.
	adminOnly := protected.Group("/")
	adminOnly.Use(middleware.RequireAdmin())
	{
		auth.RegisterUserRoutes(adminOnly, userH)
		master.RegisterMasterSizeRoutes(adminOnly, masterSizeH)
		master.RegisterMasterMaterialRoutes(adminOnly, masterMaterialH)
		master.RegisterMasterSaintsRoutes(adminOnly, masterSaintsH)
		master.RegisterMasterStyleRoutes(adminOnly, masterStyleH)
		master.RegisterMaterialComponentRoutes(
			adminOnly,
			materialComponentH,
		)
		master.RegisterMaterialComponentVariantRoutes(
			adminOnly,
			materialComponentVariantH,
		)
		productRouter.RegisterProductRoutes(
			adminOnly,
			productH,
		)

		transaction.RegisterClientRoutes(adminOnly, clientH)
		commission.RegisterCommissionRoutes(adminOnly, commissionH)
		commission.RegisterCommissionItemMaterialRoutes(
			adminOnly,
			commissionItemMaterialHandler,
		)
		cashout.RegisterCashOutRoutes(adminOnly, cashOutH)
		withdrawal.RegisterWithdrawalRoutes(adminOnly, withdrawalH)
		siteRouter.RegisterSiteRoutes(adminOnly, siteH)
		orderRequestRouter.RegisterOrderRequestRoutes(adminOnly, orderRequestH)
		purchaseOrderRouter.RegisterPurchaseOrderRoutes(
			adminOnly,
			purchaseOrderH,
		)
		purchaseOrderRouter.RegisterPurchaseRequestRoutes(adminOnly, purchaseRequestH)

		inventoryRouter.RegisterInventoryRoutes(adminOnly, inventoryH)

	}

	if err := r.Run(":" + envOr("APP_PORT", "8080")); err != nil {
		log.Fatal("Server gagal berjalan: ", err)
	}
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
