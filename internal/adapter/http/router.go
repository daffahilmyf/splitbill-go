package http

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
	"go.uber.org/zap"

	_ "github.com/daffahilmyf/split-bill-go/docs"
	"github.com/daffahilmyf/split-bill-go/internal/adapter/http/handler"
	"github.com/daffahilmyf/split-bill-go/internal/adapter/http/middleware"
	"github.com/daffahilmyf/split-bill-go/internal/app"
	"github.com/daffahilmyf/split-bill-go/internal/logging"
	"github.com/daffahilmyf/split-bill-go/internal/observability"
)

type Server struct {
	Auth          app.AuthUsecase
	Groups        app.GroupUsecase
	Expense       app.ExpenseUsecase
	Scans         app.ScanUsecase
	Logger        *zap.Logger
	Verifier      middleware.TokenVerifier
	Idempotency   app.IdempotencyStore
	AuthRateLimit gin.HandlerFunc
	ScanRateLimit gin.HandlerFunc
	ReadyCheck    func(ctx context.Context) error
}

func NewRouter(srv *Server) *gin.Engine {
	if srv.AuthRateLimit == nil {
		srv.AuthRateLimit = func(c *gin.Context) { c.Next() }
	}
	if srv.ScanRateLimit == nil {
		srv.ScanRateLimit = func(c *gin.Context) { c.Next() }
	}
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.EnforceJSON())
	r.Use(otelgin.Middleware("splitbill-api"))
	r.Use(middleware.RequestID())
	r.Use(middleware.Logging(srv.Logger))
	r.Use(middleware.Metrics())

	observability.RegisterMetrics()
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))
	r.GET("/docs/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	health := handler.NewHealthHandler(srv.ReadyCheck)
	r.GET("/health", health.Health)
	r.GET("/healthz", health.Health)
	r.GET("/ready", health.Ready)
	r.GET("/readyz", health.Ready)

	v1 := r.Group("/v1")

	authHandler := handler.NewAuthHandler(srv.Auth)
	v1.POST("/auth/register", srv.AuthRateLimit, middleware.Idempotency(srv.Idempotency), authHandler.Register)
	v1.POST("/auth/login", srv.AuthRateLimit, authHandler.Login)
	v1.POST("/auth/refresh", srv.AuthRateLimit, authHandler.Refresh)

	protected := v1.Group("")
	protected.Use(middleware.Auth(srv.Verifier))

	protected.GET("/me", authHandler.Me)

	groupsHandler := handler.NewGroupHandler(srv.Groups)
	protected.POST("/groups", middleware.Idempotency(srv.Idempotency), groupsHandler.CreateGroup)
	protected.GET("/groups", groupsHandler.ListGroups)
	protected.GET("/groups/:id", groupsHandler.GetGroup)
	protected.PATCH("/groups/:id", groupsHandler.UpdateGroup)
	protected.POST("/groups/:id/leave", groupsHandler.LeaveGroup)
	protected.POST("/groups/:id/transfer-ownership", groupsHandler.TransferOwnership)
	protected.POST("/groups/:id/members", middleware.Idempotency(srv.Idempotency), groupsHandler.AddMember)
	protected.GET("/groups/:id/members", groupsHandler.ListMembers)
	protected.DELETE("/groups/:id/members/:user_id", groupsHandler.RemoveMember)
	protected.POST("/groups/:id/invites", middleware.Idempotency(srv.Idempotency), groupsHandler.CreateInvite)
	protected.GET("/groups/:id/invites", groupsHandler.ListInvites)
	protected.GET("/invites/pending", groupsHandler.ListPendingInvites)
	protected.POST("/invites/accept", middleware.Idempotency(srv.Idempotency), groupsHandler.AcceptInvite)
	protected.POST("/invites/:id/accept", middleware.Idempotency(srv.Idempotency), groupsHandler.AcceptInviteByID)
	protected.POST("/invites/:id/revoke", groupsHandler.RevokeInvite)
	protected.POST("/invites/:id/resend", groupsHandler.ResendInvite)
	protected.POST("/invites/:id/expire", groupsHandler.ExpireInvite)
	expenseHandler := handler.NewExpenseHandler(srv.Expense)
	protected.POST("/groups/:id/expenses/itemized", middleware.Idempotency(srv.Idempotency), expenseHandler.CreateItemizedExpense)
	protected.POST("/groups/:id/expenses", middleware.Idempotency(srv.Idempotency), expenseHandler.CreateExpense)
	protected.GET("/groups/:id/expenses", expenseHandler.ListExpenses)
	protected.PUT("/groups/:id/expenses/:expense_id", middleware.Idempotency(srv.Idempotency), expenseHandler.UpdateExpense)
	protected.DELETE("/groups/:id/expenses/:expense_id", middleware.Idempotency(srv.Idempotency), expenseHandler.DeleteExpense)
	protected.POST("/groups/:id/payments", middleware.Idempotency(srv.Idempotency), expenseHandler.CreatePayment)
	protected.GET("/groups/:id/payments", expenseHandler.ListPayments)
	protected.DELETE("/groups/:id/payments/:payment_id", middleware.Idempotency(srv.Idempotency), expenseHandler.DeletePayment)
	protected.GET("/groups/:id/balances", expenseHandler.GetBalances)

	scanHandler := handler.NewScanHandler(srv.Scans)
	protected.POST("/scans", srv.ScanRateLimit, middleware.Idempotency(srv.Idempotency), scanHandler.CreateScan)
	protected.POST("/scans/:id/finalize", middleware.Idempotency(srv.Idempotency), scanHandler.FinalizeScan)
	protected.GET("/scans/:id", scanHandler.GetScan)
	protected.GET("/scans/:id/items", scanHandler.ListScanItems)

	if srv.Logger == nil {
		srv.Logger = logging.FromContext(context.TODO())
	}

	return r
}
