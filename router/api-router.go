package router

import (
	"net/http"

	"github.com/QuantumNous/new-api/controller"
	"github.com/QuantumNous/new-api/middleware"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service/authz"
	"github.com/QuantumNous/new-api/setting/system_setting"

	// Import oauth package to register providers via init()
	_ "github.com/QuantumNous/new-api/oauth"

	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
)

func SetApiRouter(router *gin.Engine) {
	apiRouter := router.Group("/api")
	apiRouter.Use(middleware.RouteTag("api"))
	apiRouter.Use(gzip.Gzip(gzip.DefaultCompression))
	apiRouter.Use(middleware.AccessTokenAudit())
	apiRouter.Use(middleware.BodyStorageCleanup()) // 清理请求体存储
	apiRouter.Use(middleware.GlobalAPIRateLimit())
	anonymousRequestBodyLimit := middleware.AnonymousRequestBodyLimit()
	{
		apiRouter.GET("/setup", controller.GetSetup)
		apiRouter.POST("/setup", anonymousRequestBodyLimit, controller.PostSetup)
		apiRouter.GET("/status", controller.GetStatus)
		apiRouter.GET("/uptime/status", controller.GetUptimeKumaStatus)
		apiRouter.GET("/models", middleware.UserAuth(), controller.DashboardListModels)
		apiRouter.GET("/status/test", middleware.AdminAuth(), controller.TestStatus)
		apiRouter.GET("/notice", controller.GetNotice)
		apiRouter.GET("/user-agreement", controller.GetUserAgreement)
		apiRouter.GET("/privacy-policy", controller.GetPrivacyPolicy)
		apiRouter.GET("/about", controller.GetAbout)
		//apiRouter.GET("/midjourney", controller.GetMidjourney)
		apiRouter.GET("/home_page_content", controller.GetHomePageContent)
		apiRouter.GET("/pricing", middleware.DisableCache(), middleware.HeaderNavModuleAuth("pricing"), controller.GetPricing)
		perfMetricsRoute := apiRouter.Group("/perf-metrics")
		perfMetricsRoute.Use(middleware.DisableCache(), middleware.HeaderNavModulePublicOrUserAuth("pricing"))
		{
			perfMetricsRoute.GET("/summary", controller.GetPerfMetricsSummary)
			perfMetricsRoute.GET("", controller.GetPerfMetrics)
		}
		apiRouter.GET("/rankings", middleware.HeaderNavModuleAuth("rankings"), controller.GetRankings)
		apiRouter.GET("/welfare-apis", middleware.TryUserAuth(), middleware.DisableCache(), controller.GetWelfareApis)
		apiRouter.GET("/service-status", middleware.TryUserAuth(), middleware.DisableCache(), controller.GetServiceStatus)
		// Upstream health is read from live traffic, so the console must not cache it.
		apiRouter.GET("/upstream-status", middleware.DisableCache(), controller.GetUpstreamStatus)
		apiRouter.GET("/verification", middleware.DisableCache(), middleware.EmailVerificationRateLimit(), middleware.TurnstileCheck(), middleware.GeeTestCheck(system_setting.GeeTestActionEmailVerify), controller.SendEmailVerification)
		apiRouter.GET("/reset_password", middleware.DisableCache(), middleware.CriticalRateLimit(), middleware.EmailVerificationRateLimit(), middleware.TurnstileCheck(), middleware.GeeTestCheck(system_setting.GeeTestActionPasswordReset), controller.SendPasswordResetEmail)
		apiRouter.POST("/user/reset", middleware.DisableCache(), middleware.CriticalRateLimit(), anonymousRequestBodyLimit, controller.ResetPassword)
		// OAuth routes - specific routes must come before :provider wildcard
		apiRouter.POST("/oauth/state", middleware.CriticalRateLimit(), middleware.DisableCache(), middleware.TryUserAuth(), anonymousRequestBodyLimit, controller.GenerateOAuthCode)
		apiRouter.POST("/oauth/email/bind/start", middleware.UserAuth(), middleware.CriticalRateLimit(), middleware.UserCriticalRateLimit("account-security"), middleware.EmailVerificationRateLimit(), middleware.DisableCache(), controller.EmailBindStart)
		apiRouter.POST("/oauth/email/bind/resend", middleware.UserAuth(), middleware.CriticalRateLimit(), middleware.UserCriticalRateLimit("account-security"), middleware.EmailVerificationRateLimit(), middleware.DisableCache(), controller.EmailBindResend)
		apiRouter.POST("/oauth/email/bind", middleware.UserAuth(), middleware.CriticalRateLimit(), middleware.UserCriticalRateLimit("account-security"), middleware.DisableCache(), controller.EmailBind)
		// WeChat uses its existing authorization-code service.
		apiRouter.GET("/oauth/wechat", middleware.CriticalRateLimit(), middleware.DisableCache(), controller.WeChatAuth)
		apiRouter.POST("/oauth/wechat/bind", middleware.UserAuth(), middleware.CriticalRateLimit(), controller.WeChatBind)
		apiRouter.GET("/oauth/telegram/login", middleware.CriticalRateLimit(), middleware.DisableCache(), controller.TelegramLegacyAuth)
		apiRouter.POST("/oauth/telegram/bind/start", middleware.UserAuth(), middleware.CriticalRateLimit(), middleware.DisableCache(), controller.TelegramLegacyAuth)
		apiRouter.GET("/oauth/telegram/bind/:flow_token", middleware.CriticalRateLimit(), middleware.DisableCache(), controller.TelegramLegacyAuth)
		// Standard OAuth providers (GitHub, Discord, OIDC, LinuxDO, Telegram) - unified route
		apiRouter.GET("/oauth/:provider", middleware.CriticalRateLimit(), middleware.DisableCache(), middleware.TryUserAuth(), controller.HandleOAuth)
		apiRouter.GET("/ratio_config", middleware.CriticalRateLimit(), controller.GetRatioConfig)

		apiRouter.POST("/stripe/webhook", anonymousRequestBodyLimit, controller.StripeWebhook)
		apiRouter.POST("/creem/webhook", anonymousRequestBodyLimit, controller.CreemWebhook)
		apiRouter.POST("/waffo/webhook", anonymousRequestBodyLimit, controller.WaffoWebhook)
		// :env separates test vs prod URLs so the operator can register each
		// in Pancake's matching webhook slot; handler enforces env match.
		apiRouter.POST("/waffo-pancake/webhook/:env", anonymousRequestBodyLimit, controller.WaffoPancakeWebhook)

		// Universal secure verification routes
		apiRouter.GET("/verify/methods", middleware.UserAuth(), middleware.DisableCache(), controller.GetVerificationMethods)
		apiRouter.POST("/verify", middleware.UserAuth(), middleware.CriticalRateLimit(), middleware.UserCriticalRateLimit("security-verification"), middleware.DisableCache(), controller.UniversalVerify)

		userRoute := apiRouter.Group("/user")
		{
			userRoute.POST("/auth/refresh", middleware.SessionCookieOriginGuard(), middleware.CriticalRateLimit(), middleware.DisableCache(), controller.RefreshAuth)
			userRoute.POST("/auth/logout", middleware.SessionCookieOriginGuard(), middleware.CriticalRateLimit(), middleware.DisableCache(), controller.AuthLogout)
			userRoute.POST("/register", middleware.CriticalRateLimit(), anonymousRequestBodyLimit, middleware.TurnstileCheck(), middleware.GeeTestCheck(system_setting.GeeTestActionRegister), controller.Register)
			userRoute.GET("/login/encryption-key", middleware.DisableCache(), controller.GetPasswordEncryptionKey)
			userRoute.POST("/login", middleware.CriticalRateLimit(), middleware.DisableCache(), anonymousRequestBodyLimit, middleware.TurnstileCheck(), middleware.GeeTestCheck(system_setting.GeeTestActionLogin), controller.Login)
			userRoute.POST("/login/2fa", middleware.CriticalRateLimit(), middleware.DisableCache(), anonymousRequestBodyLimit, controller.Verify2FALogin)
			userRoute.POST("/login/verify", middleware.CriticalRateLimit(), middleware.DisableCache(), anonymousRequestBodyLimit, controller.VerifyLogin)
			userRoute.POST("/login/passkey/begin", middleware.CriticalRateLimit(), middleware.DisableCache(), anonymousRequestBodyLimit, controller.LoginPasskeyBegin)
			userRoute.POST("/login/passkey/finish", middleware.CriticalRateLimit(), middleware.DisableCache(), anonymousRequestBodyLimit, controller.LoginPasskeyFinish)
			userRoute.POST("/passkey/login/begin", middleware.CriticalRateLimit(), middleware.DisableCache(), anonymousRequestBodyLimit, controller.PasskeyLoginBegin)
			userRoute.POST("/passkey/login/finish", middleware.CriticalRateLimit(), middleware.DisableCache(), anonymousRequestBodyLimit, controller.PasskeyLoginFinish)
			//userRoute.POST("/tokenlog", middleware.CriticalRateLimit(), controller.TokenLog)
			userRoute.POST("/epay/notify", anonymousRequestBodyLimit, controller.EpayNotify)
			userRoute.GET("/epay/notify", controller.EpayNotify)
			// 支付宝官方通道：通知由支付宝服务器直接 POST 过来，没有会话，
			// 所以入账只认这一条路径上的验签结果。
			userRoute.POST("/alipay/notify", anonymousRequestBodyLimit, controller.AlipayNotify)
			userRoute.GET("/alipay/return", controller.AlipayReturn)
			userRoute.POST("/wechat/notify", anonymousRequestBodyLimit, controller.WechatNotify)
			userRoute.GET("/groups", controller.GetUserGroups)

			selfRoute := userRoute.Group("/")
			selfRoute.Use(middleware.DisableCache(), middleware.UserAuth())
			{
				selfRoute.GET("/sessions", middleware.DisableCache(), controller.GetLoginSessions)
				selfRoute.DELETE("/sessions/:sid", middleware.DisableCache(), controller.DeleteLoginSession)
				selfRoute.POST("/sessions/revoke-others", middleware.DisableCache(), controller.RevokeOtherLoginSessions)
				selfRoute.GET("/self/groups", controller.GetUserGroups)
				selfRoute.GET("/self", controller.GetSelf)
				selfRoute.GET("/models", controller.GetUserModels)
				selfRoute.PUT("/self", middleware.CriticalRateLimit(), middleware.DisableCache(), controller.UpdateSelf)
				selfRoute.DELETE("/self", middleware.DisableCache(), controller.DeleteSelf)
				accessTokenRoute := selfRoute.Group("/access_tokens")
				accessTokenRoute.Use(middleware.DisableCache())
				{
					accessTokenRoute.GET("", controller.ListAccessTokens)
					accessTokenRoute.GET("/catalog", controller.GetAccessTokenCatalog)
					accessTokenRoute.GET("/scopes", controller.GetAccessTokenScopes)
					accessTokenRoute.POST("", middleware.CriticalRateLimit(), middleware.UserCriticalRateLimit("access-token"), controller.CreateAccessToken)
					accessTokenRoute.PATCH("/:id", middleware.CriticalRateLimit(), middleware.UserCriticalRateLimit("access-token"), controller.UpdateAccessToken)
					accessTokenRoute.DELETE("/:id", middleware.CriticalRateLimit(), middleware.UserCriticalRateLimit("access-token"), controller.DeleteAccessToken)
					accessTokenRoute.DELETE("/legacy", middleware.CriticalRateLimit(), middleware.UserCriticalRateLimit("access-token"), controller.RevokeLegacyAccessToken)
				}
				selfRoute.GET("/passkey", controller.PasskeyStatus)
				selfRoute.POST("/passkey/register/begin", middleware.UserCriticalRateLimit("security-verification"), middleware.DisableCache(), controller.PasskeyRegisterBegin)
				selfRoute.POST("/passkey/register/finish", middleware.UserCriticalRateLimit("security-verification"), middleware.DisableCache(), controller.PasskeyRegisterFinish)
				selfRoute.POST("/passkey/verify/begin", middleware.UserCriticalRateLimit("security-verification"), middleware.DisableCache(), controller.PasskeyVerifyBegin)
				selfRoute.POST("/passkey/verify/finish", middleware.UserCriticalRateLimit("security-verification"), middleware.DisableCache(), controller.PasskeyVerifyFinish)
				selfRoute.DELETE("/passkey", middleware.DisableCache(), controller.PasskeyDelete)
				selfRoute.GET("/aff", controller.GetAffCode)
				selfRoute.GET("/topup/info", controller.GetTopUpInfo)
				selfRoute.GET("/topup/self", controller.GetUserTopUps)
				selfRoute.POST("/topup", middleware.CriticalRateLimit(), controller.TopUp)
				selfRoute.POST("/pay", middleware.CriticalRateLimit(), controller.RequestEpay)
				selfRoute.POST("/amount", controller.RequestAmount)
				selfRoute.POST("/alipay/pay", middleware.CriticalRateLimit(), controller.RequestAlipay)
				selfRoute.GET("/alipay/status", controller.AlipayOrderStatus)
				selfRoute.POST("/wechat/pay", middleware.CriticalRateLimit(), controller.RequestWechat)
				selfRoute.GET("/wechat/status", controller.WechatOrderStatus)
				selfRoute.POST("/stripe/pay", middleware.CriticalRateLimit(), controller.RequestStripePay)
				selfRoute.POST("/stripe/amount", controller.RequestStripeAmount)
				selfRoute.POST("/creem/pay", middleware.CriticalRateLimit(), controller.RequestCreemPay)
				selfRoute.POST("/waffo/amount", controller.RequestWaffoAmount)
				selfRoute.POST("/waffo/pay", middleware.CriticalRateLimit(), controller.RequestWaffoPay)
				selfRoute.POST("/waffo-pancake/amount", controller.RequestWaffoPancakeAmount)
				selfRoute.POST("/waffo-pancake/pay", middleware.CriticalRateLimit(), controller.RequestWaffoPancakePay)
				selfRoute.POST("/aff_transfer", middleware.UserCriticalRateLimit("aff-transfer"), controller.TransferAffQuota)
				selfRoute.GET("/aff/withdrawals", controller.GetMyAffWithdrawals)
				selfRoute.POST("/aff/withdrawals", middleware.UserCriticalRateLimit("aff-withdraw"), controller.CreateMyAffWithdrawal)
				selfRoute.PUT("/setting", controller.UpdateUserSetting)

				// 2FA routes
				selfRoute.GET("/2fa/status", controller.Get2FAStatus)
				selfRoute.POST("/2fa/setup", middleware.UserCriticalRateLimit("security-verification"), middleware.DisableCache(), controller.Setup2FA)
				selfRoute.POST("/2fa/enable", middleware.UserCriticalRateLimit("security-verification"), middleware.DisableCache(), controller.Enable2FA)
				selfRoute.POST("/2fa/disable", middleware.DisableCache(), controller.Disable2FA)
				selfRoute.POST("/2fa/backup_codes", middleware.DisableCache(), controller.RegenerateBackupCodes)

				// Check-in routes
				selfRoute.GET("/checkin", controller.GetCheckinStatus)
				selfRoute.POST("/checkin", middleware.TurnstileCheck(), middleware.GeeTestCheck(system_setting.GeeTestActionCheckin), controller.DoCheckin)

				// Lottery routes
				selfRoute.GET("/lottery/status", controller.GetLotteryStatus)
				selfRoute.POST("/lottery/draw", middleware.CriticalRateLimit(), controller.DoLotteryDraw)
				selfRoute.GET("/lottery/ranking", controller.GetLotteryRanking)
				selfRoute.GET("/lottery/public-wins", controller.GetLotteryPublicWins)

				// Lucky wheel routes
				selfRoute.GET("/wheel/status", controller.GetWheelStatus)
				selfRoute.POST("/wheel/spin", middleware.CriticalRateLimit(), controller.SpinWheel)
				selfRoute.GET("/wheel/records", controller.GetMyWheelWins)
				selfRoute.PUT("/wheel/records/:id/address", controller.SubmitMyWheelWinAddress)
				selfRoute.GET("/wheel/public-wins", controller.GetWheelPublicWins)

				// Welfare chest routes
				selfRoute.GET("/welfare-chests/status", controller.GetWelfareChestsStatus)
				selfRoute.POST("/welfare-chests/open", middleware.CriticalRateLimit(), controller.OpenWelfareChest)
				selfRoute.GET("/welfare-chests/ranking", controller.GetWelfareChestsRanking)

				// Claim code routes (user side)
				selfRoute.POST("/claim-codes/redeem", middleware.CriticalRateLimit(), controller.RedeemClaimCode)
				selfRoute.GET("/claim-codes/records", controller.GetMyClaimCodeClaims)
				selfRoute.PUT("/claim-codes/records/:id/address", controller.SubmitMyClaimCodeAddress)

				// Reward routes
				selfRoute.GET("/rewards/pending", controller.GetMyRewardsPending)
				selfRoute.GET("/rewards/history", controller.GetMyRewardsHistory)
				selfRoute.POST("/rewards/:id/claim", middleware.CriticalRateLimit(), controller.ClaimMyReward)

				// Ticket routes (user side)
				selfRoute.GET("/tickets", controller.ListMyTickets)
				selfRoute.POST("/tickets", middleware.CriticalRateLimit(), controller.CreateMyTicket)
				selfRoute.GET("/tickets/:id", controller.GetMyTicket)
				selfRoute.POST("/tickets/:id/messages", middleware.CriticalRateLimit(), controller.ReplyMyTicket)
				selfRoute.PUT("/tickets/:id/resolve", controller.ResolveMyTicket)
				selfRoute.PUT("/tickets/:id/archive", controller.ArchiveMyTicket)
				selfRoute.POST("/ticket-uploads", middleware.UploadRateLimit(), controller.UploadTicketAttachment)
				selfRoute.GET("/ticket-uploads/:attachmentId", controller.GetTicketAttachment)

				// Invoice routes (user side)
				selfRoute.GET("/invoices", controller.GetMyInvoices)
				selfRoute.GET("/invoices/orders", controller.GetMyInvoiceOrders)
				selfRoute.POST("/invoices", middleware.CriticalRateLimit(), controller.CreateMyInvoice)
				selfRoute.GET("/invoices/:id/file", controller.DownloadMyInvoice)

				// Purchase agreement routes (user side)
				selfRoute.GET("/purchase-agreement", controller.GetPurchaseAgreement)
				selfRoute.POST("/purchase-agreement/sign", controller.SignPurchaseAgreement)
				selfRoute.POST("/purchase-agreement/confirm", middleware.CriticalRateLimit(), controller.ConfirmPurchaseAgreement)

				// Custom OAuth bindings
				selfRoute.GET("/oauth/bindings", controller.GetUserOAuthBindings)
				selfRoute.DELETE("/oauth/bindings/:provider_id", controller.UnbindCustomOAuth)
			}

			adminRoute := userRoute.Group("/")
			adminRoute.Use(middleware.AdminAuth())
			{
				adminRoute.GET("/", controller.GetAllUsers)
				adminRoute.GET("/topup", controller.GetAllTopUps)
				adminRoute.POST("/topup/complete", controller.AdminCompleteTopUp)
				adminRoute.GET("/search", controller.SearchUsers)

				// Admin reward routes
				adminRoute.GET("/rewards/users", controller.SearchRewardUsers)
				adminRoute.POST("/rewards/campaigns/preview", controller.PreviewRewardCampaign)
				adminRoute.POST("/rewards/campaigns", controller.IssueRewardCampaign)
				adminRoute.GET("/rewards/campaigns", controller.ListRewardCampaigns)
				adminRoute.GET("/rewards/campaigns/:id/grants", controller.ListRewardCampaignGrants)
				adminRoute.POST("/rewards/campaigns/:id/revoke", controller.RevokeRewardCampaign)
				adminRoute.GET("/:id/oauth/bindings", controller.GetUserOAuthBindingsByAdmin)
				adminRoute.DELETE("/:id/oauth/bindings/:provider_id", controller.UnbindCustomOAuthByAdmin)
				adminRoute.DELETE("/:id/bindings/:binding_type", controller.AdminClearUserBinding)
				adminRoute.GET("/:id", controller.GetUser)
				adminRoute.POST("/", controller.CreateUser)
				adminRoute.POST("/manage", controller.ManageUser)
				adminRoute.PUT("/", controller.UpdateUser)
				adminRoute.DELETE("/:id", controller.DeleteUser)
				adminRoute.DELETE("/:id/reset_passkey", controller.AdminResetPasskey)

				// Admin 2FA routes
				adminRoute.GET("/2fa/stats", controller.Admin2FAStats)
				adminRoute.DELETE("/:id/2fa", controller.AdminDisable2FA)
			}
		}

		// Subscription billing (plans, purchase, admin management)
		subscriptionRoute := apiRouter.Group("/subscription")
		subscriptionRoute.Use(middleware.UserAuth())
		{
			subscriptionRoute.GET("/plans", controller.GetSubscriptionPlans)
			subscriptionRoute.GET("/self", controller.GetSubscriptionSelf)
			subscriptionRoute.PUT("/self/preference", controller.UpdateSubscriptionPreference)
			subscriptionRoute.POST("/self/reset_quota", middleware.CriticalRateLimit(), controller.SubscriptionResetQuotaNow)
			subscriptionRoute.POST("/balance/pay", middleware.CriticalRateLimit(), controller.SubscriptionRequestBalancePay)
			subscriptionRoute.POST("/epay/pay", middleware.CriticalRateLimit(), controller.SubscriptionRequestEpay)
			subscriptionRoute.POST("/alipay/pay", middleware.CriticalRateLimit(), controller.SubscriptionRequestAlipay)
			subscriptionRoute.GET("/alipay/status", controller.SubscriptionAlipayOrderStatus)
			subscriptionRoute.POST("/wechat/pay", middleware.CriticalRateLimit(), controller.SubscriptionRequestWechat)
			subscriptionRoute.GET("/wechat/status", controller.SubscriptionWechatOrderStatus)
			subscriptionRoute.POST("/stripe/pay", middleware.CriticalRateLimit(), controller.SubscriptionRequestStripePay)
			subscriptionRoute.POST("/creem/pay", middleware.CriticalRateLimit(), controller.SubscriptionRequestCreemPay)
			subscriptionRoute.POST("/waffo-pancake/pay", middleware.CriticalRateLimit(), controller.SubscriptionRequestWaffoPancakePay)
		}
		subscriptionAdminRoute := apiRouter.Group("/subscription/admin")
		subscriptionAdminRoute.Use(middleware.AdminAuth())
		{
			subscriptionAdminRoute.GET("/plans", controller.AdminListSubscriptionPlans)
			subscriptionAdminRoute.POST("/plans", controller.AdminCreateSubscriptionPlan)
			subscriptionAdminRoute.PUT("/plans/:id", controller.AdminUpdateSubscriptionPlan)
			subscriptionAdminRoute.PATCH("/plans/:id", controller.AdminUpdateSubscriptionPlanStatus)
			subscriptionAdminRoute.DELETE("/plans/:id", controller.AdminDeleteSubscriptionPlan)
			subscriptionAdminRoute.POST("/bind", controller.AdminBindSubscription)
			subscriptionAdminRoute.POST("/plans/:id/subscriptions/reset", controller.AdminResetPlanSubscriptions)

			// User subscription management (admin)
			subscriptionAdminRoute.GET("/subscriptions", controller.AdminListAllSubscriptions)
			subscriptionAdminRoute.GET("/users/:id/subscriptions", controller.AdminListUserSubscriptions)
			subscriptionAdminRoute.POST("/users/:id/subscriptions", controller.AdminCreateUserSubscription)
			subscriptionAdminRoute.POST("/users/:id/subscriptions/reset", controller.AdminResetUserSubscriptionsByPlan)
			subscriptionAdminRoute.POST("/user_subscriptions/:id/invalidate", controller.AdminInvalidateUserSubscription)
			subscriptionAdminRoute.DELETE("/user_subscriptions/:id", controller.AdminDeleteUserSubscription)

			// Each user's enabled API keys, for the board on the subscription console.
			subscriptionAdminRoute.GET("/api-keys", controller.AdminListEnabledApiKeys)
			// Revealing one key needs a fresh step-up proof bound to that key.
			subscriptionAdminRoute.POST("/api-keys/:id/reveal",
				middleware.CriticalRateLimit(),
				middleware.DisableCache(),
				controller.AdminGetUserApiKey,
			)
		}

		// Invoice management (admin console)
		invoiceAdminRoute := apiRouter.Group("/invoice")
		invoiceAdminRoute.Use(middleware.AdminAuth())
		{
			invoiceAdminRoute.GET("/", controller.ListInvoicesAdmin)
			invoiceAdminRoute.GET("/setting", controller.GetInvoiceSettingAdmin)
			invoiceAdminRoute.PUT("/setting", controller.UpdateInvoiceSettingAdmin)
			invoiceAdminRoute.GET("/signatures", controller.ListAgreementSignaturesAdmin)
			invoiceAdminRoute.GET("/:id", controller.GetInvoiceAdmin)
			invoiceAdminRoute.PUT("/:id/review", controller.ReviewInvoiceAdmin)
			invoiceAdminRoute.POST("/:id/issue", middleware.UploadRateLimit(), controller.IssueInvoiceAdmin)
			invoiceAdminRoute.GET("/:id/file", controller.DownloadInvoiceAdmin)
		}

		// Referral withdrawal management (admin console)
		affWithdrawalAdminRoute := apiRouter.Group("/aff_withdrawals")
		affWithdrawalAdminRoute.Use(middleware.AdminAuth())
		{
			affWithdrawalAdminRoute.GET("/", controller.ListAffWithdrawalsAdmin)
			affWithdrawalAdminRoute.PUT("/:id", controller.ReviewAffWithdrawalAdmin)
		}

		// Subscription payment callbacks (no auth)
		apiRouter.POST("/subscription/epay/notify", anonymousRequestBodyLimit, controller.SubscriptionEpayNotify)
		apiRouter.GET("/subscription/epay/notify", controller.SubscriptionEpayNotify)
		apiRouter.GET("/subscription/epay/return", controller.SubscriptionEpayReturn)
		apiRouter.POST("/subscription/epay/return", anonymousRequestBodyLimit, controller.SubscriptionEpayReturn)
		apiRouter.POST("/subscription/alipay/notify", anonymousRequestBodyLimit, controller.SubscriptionAlipayNotify)
		apiRouter.GET("/subscription/alipay/return", controller.SubscriptionAlipayReturn)
		apiRouter.POST("/subscription/wechat/notify", anonymousRequestBodyLimit, controller.SubscriptionWechatNotify)
		optionRoute := apiRouter.Group("/option")
		optionRoute.Use(middleware.RootAuth())
		{
			optionRoute.GET("/", controller.GetOptions)
			optionRoute.GET("/request_policy", controller.GetRequestPolicy)
			optionRoute.PATCH("/request_policy", controller.UpdateRequestPolicy)
			optionRoute.PUT("/", controller.UpdateOption)
			optionRoute.PUT("/passkey/domains", controller.UpdatePasskeyDomains)
			optionRoute.GET("/model_pricing", controller.GetModelPricingConfig)
			optionRoute.GET("/model_pricing/issues", controller.GetModelPricingIssues)
			optionRoute.PATCH("/model_pricing", controller.UpdateModelPricingConfig)
			optionRoute.POST("/model_pricing/convert", controller.PreviewModelPricingConversion)
			optionRoute.POST("/model_pricing/preview", controller.PreviewModelPricing)
			optionRoute.POST("/payment_compliance", controller.ConfirmPaymentCompliance)
			optionRoute.GET("/channel_affinity_cache", controller.GetChannelAffinityCacheStats)
			optionRoute.DELETE("/channel_affinity_cache", controller.ClearChannelAffinityCache)
			optionRoute.POST("/rest_model_ratio", controller.ResetModelRatio)
			optionRoute.GET("/waffo-pancake/catalog", controller.ListWaffoPancakeCatalog)
			optionRoute.POST("/waffo-pancake/pair", controller.CreateWaffoPancakePair)
			optionRoute.POST("/waffo-pancake/save", controller.SaveWaffoPancake)
			optionRoute.POST("/waffo-pancake/subscription-product", controller.CreateWaffoPancakeSubscriptionProduct)
			optionRoute.GET("/waffo-pancake/subscription-product-options", controller.ListWaffoPancakeSubscriptionProductOptions)
		}

		// Custom OAuth provider management (root only)
		customOAuthRoute := apiRouter.Group("/custom-oauth-provider")
		customOAuthRoute.Use(middleware.RootAuth())
		{
			customOAuthRoute.POST("/discovery", controller.FetchCustomOAuthDiscovery)
			customOAuthRoute.GET("/", controller.GetCustomOAuthProviders)
			customOAuthRoute.GET("/:id", controller.GetCustomOAuthProvider)
			customOAuthRoute.POST("/", controller.CreateCustomOAuthProvider)
			customOAuthRoute.PUT("/:id", controller.UpdateCustomOAuthProvider)
			customOAuthRoute.DELETE("/:id", controller.DeleteCustomOAuthProvider)
		}
		performanceRoute := apiRouter.Group("/performance")
		performanceRoute.Use(middleware.RootAuth())
		{
			performanceRoute.GET("/stats", controller.GetPerformanceStats)
			performanceRoute.DELETE("/disk_cache", controller.ClearDiskCache)
			performanceRoute.POST("/reset_stats", controller.ResetPerformanceStats)
			performanceRoute.POST("/gc", controller.ForceGC)
			performanceRoute.GET("/logs", controller.GetLogFiles)
			performanceRoute.DELETE("/logs", controller.CleanupLogFiles)
		}
		ratioSyncRoute := apiRouter.Group("/ratio_sync")
		ratioSyncRoute.Use(middleware.RootAuth())
		{
			ratioSyncRoute.GET("/channels", controller.GetSyncableChannels)
			ratioSyncRoute.POST("/fetch", controller.FetchUpstreamRatios)
		}
		taskPluginRoute := apiRouter.Group("/plugin/task")
		taskPluginRoute.Use(middleware.RootAuth())
		{
			taskPluginRoute.GET("", controller.ListTaskPlugins)
			taskPluginRoute.POST("", controller.UploadTaskPlugin)
			taskPluginRoute.PUT("", controller.UploadTaskPlugin)
			taskPluginRoute.GET("/runtime/status", controller.GetTaskPluginRuntime)
			taskPluginRoute.GET("/marketplace/sources", controller.GetTaskPluginMarketplaceSources)
			taskPluginRoute.PUT("/marketplace/sources", controller.UpdateTaskPluginMarketplaceSources)
			taskPluginRoute.GET("/:key", controller.GetTaskPlugin)
			taskPluginRoute.GET("/:key/icon", controller.GetTaskPluginIcon)
			taskPluginRoute.GET("/:key/versions", controller.GetTaskPluginVersions)
			taskPluginRoute.POST("/:key/activate", controller.ActivateTaskPlugin)
			taskPluginRoute.POST("/:key/status", controller.SetTaskPluginStatus)
			taskPluginRoute.POST("/:key/dryrun", controller.DryRunTaskPlugin)
			taskPluginRoute.DELETE("/:key/versions/:version", controller.DeleteTaskPluginVersion)
		}
		handlePermissionRoute(apiRouter.Group("", middleware.AdminAuth()), http.MethodGet, "/task_plugin_options", authz.TaskPluginBind, controller.GetTaskPluginOptions)
		// Channel editors read the instances to bind them; changing them is
		// plugin management, as installing a plugin is.
		handlePermissionRoute(apiRouter.Group("", middleware.AdminAuth()), http.MethodGet, "/request_plugin/instances", authz.TaskPluginBind, controller.GetRequestPluginInstances)
		requestPluginRoute := apiRouter.Group("/request_plugin")
		requestPluginRoute.Use(middleware.RootAuth())
		{
			requestPluginRoute.PUT("/instances", controller.UpdateRequestPluginInstances)
			requestPluginRoute.POST("/dry_run", controller.DryRunRequestPlugins)
		}
		registerChannelRoutes(apiRouter)
		registerAuthzRoutes(apiRouter)
		tokenRoute := apiRouter.Group("/token")
		tokenRoute.Use(middleware.UserAuth())
		tokenRoute.Use(middleware.TokenOperationAudit())
		{
			tokenRoute.GET("/", controller.GetAllTokens)
			tokenRoute.GET("/search", middleware.SearchRateLimit(), controller.SearchTokens)
			tokenRoute.GET("/auto-groups", controller.GetTokenAutoGroups)
			tokenRoute.GET("/:id", controller.GetToken)
			tokenRoute.POST("/:id/key", middleware.CriticalRateLimit(), middleware.DisableCache(), controller.GetTokenKey)
			tokenRoute.POST("/", controller.AddToken)
			tokenRoute.PUT("/", controller.UpdateToken)
			tokenRoute.DELETE("/:id", controller.DeleteToken)
			tokenRoute.POST("/batch", controller.DeleteTokenBatch)
			tokenRoute.POST("/batch/keys", middleware.CriticalRateLimit(), middleware.DisableCache(), controller.GetTokenKeysBatch)
		}

		usageRoute := apiRouter.Group("/usage")
		usageRoute.Use(middleware.CORS(), middleware.CriticalRateLimit())
		{
			tokenUsageRoute := usageRoute.Group("/token")
			tokenUsageRoute.Use(middleware.TokenAuthReadOnly())
			{
				tokenUsageRoute.GET("/", controller.GetTokenUsage)
			}
		}

		redemptionRoute := apiRouter.Group("/redemption")
		redemptionRoute.Use(middleware.AdminAuth())
		{
			redemptionRoute.GET("/", controller.GetAllRedemptions)
			redemptionRoute.GET("/search", controller.SearchRedemptions)
			redemptionRoute.GET("/:id", controller.GetRedemption)
			redemptionRoute.POST("/", controller.AddRedemption)
			redemptionRoute.POST("/batch", controller.DeleteRedemptionBatch)
			redemptionRoute.PUT("/", controller.UpdateRedemption)
			redemptionRoute.DELETE("/invalid", controller.DeleteInvalidRedemption)
			redemptionRoute.DELETE("/:id", controller.DeleteRedemption)
		}
		wheelAdminRoute := apiRouter.Group("/wheel")
		wheelAdminRoute.Use(middleware.AdminAuth())
		{
			wheelAdminRoute.GET("/overview", controller.AdminGetWheelOverview)
			wheelAdminRoute.GET("/setting", controller.AdminGetWheelSetting)
			wheelAdminRoute.PUT("/setting", controller.AdminUpdateWheelSetting)
			wheelAdminRoute.GET("/prizes", controller.AdminListWheelPrizes)
			wheelAdminRoute.POST("/prizes", controller.AdminCreateWheelPrize)
			wheelAdminRoute.PUT("/prizes/chances", controller.AdminUpdateWheelPrizeChances)
			wheelAdminRoute.PUT("/prizes/:id", controller.AdminUpdateWheelPrize)
			wheelAdminRoute.DELETE("/prizes/:id", controller.AdminDeleteWheelPrize)
			wheelAdminRoute.POST("/prizes/:id/stock", controller.AdminAdjustWheelPrizeStock)
			wheelAdminRoute.GET("/prizes/:id/codes", controller.AdminListWheelPrizeCodes)
			wheelAdminRoute.POST("/prizes/:id/codes", controller.AdminAddWheelPrizeCodes)
			wheelAdminRoute.DELETE("/prizes/:id/codes/:codeId", controller.AdminDeleteWheelPrizeCode)
			wheelAdminRoute.GET("/records", controller.AdminListWheelWins)
			wheelAdminRoute.POST("/records/:id/ship", controller.AdminShipWheelWin)
			wheelAdminRoute.POST("/records/:id/deliver", controller.AdminDeliverWheelWin)
			wheelAdminRoute.POST("/records/:id/cancel", controller.AdminCancelWheelWin)
			wheelAdminRoute.GET("/draw-grants", controller.AdminListWheelDrawGrants)
			wheelAdminRoute.PUT("/draw-grants", controller.AdminSaveWheelDrawGrant)
			wheelAdminRoute.DELETE("/draw-grants/:userId", controller.AdminDeleteWheelDrawGrant)
		}
		claimCodeAdminRoute := apiRouter.Group("/claim-codes")
		claimCodeAdminRoute.Use(middleware.AdminAuth())
		{
			claimCodeAdminRoute.GET("", controller.AdminListClaimCodes)
			claimCodeAdminRoute.POST("", controller.AdminCreateClaimCodes)
			claimCodeAdminRoute.GET("/overview", controller.AdminGetClaimCodeOverview)
			claimCodeAdminRoute.GET("/groups", controller.AdminGetClaimCodeOptions)
			claimCodeAdminRoute.GET("/claims", controller.AdminListClaimCodeClaims)
			claimCodeAdminRoute.POST("/claims/:id/ship", controller.AdminShipClaimCodeClaim)
			claimCodeAdminRoute.POST("/claims/:id/deliver", controller.AdminDeliverClaimCodeClaim)
			claimCodeAdminRoute.POST("/claims/:id/cancel", controller.AdminCancelClaimCodeClaim)
			claimCodeAdminRoute.PUT("/:id", controller.AdminUpdateClaimCode)
			claimCodeAdminRoute.DELETE("/:id", controller.AdminDeleteClaimCode)
			claimCodeAdminRoute.GET("/:id/cards", controller.AdminListClaimCodeCards)
			claimCodeAdminRoute.POST("/:id/cards", controller.AdminAddClaimCodeCards)
			claimCodeAdminRoute.DELETE("/:id/cards/:cardId", controller.AdminDeleteClaimCodeCard)
		}
		serviceStatusAdminRoute := apiRouter.Group("/service-status/admin")
		serviceStatusAdminRoute.Use(middleware.AdminAuth())
		{
			serviceStatusAdminRoute.GET("/settings", controller.GetServiceStatusAdminSettings)
			serviceStatusAdminRoute.PUT("/settings", controller.UpdateServiceStatusAdminSettings)
			serviceStatusAdminRoute.POST("/probe", controller.ProbeAllServiceStatusTargets)
			serviceStatusAdminRoute.POST("/probe/:id", controller.ProbeServiceStatusTargetNow)
			serviceStatusAdminRoute.DELETE("/samples", controller.ClearServiceStatusSamples)
		}

		// Ticket console: a standalone panel with its own accounts and sessions.
		// Nothing here uses the site user auth, so客服 doesn't need a site account.
		ticketConsoleRoute := apiRouter.Group("/ticket-console")
		{
			ticketConsoleRoute.POST("/auth/login", middleware.CriticalRateLimit(), controller.TicketAgentLogin)
			ticketConsoleRoute.POST("/auth/bootstrap", middleware.CriticalRateLimit(), controller.TicketAgentBootstrap)
			ticketConsoleRoute.POST("/auth/logout", controller.TicketAgentLogout)

			ticketConsoleRoute.GET("/auth/self", middleware.TicketAgentAuth(""), controller.TicketAgentSelf)
			ticketConsoleRoute.PUT("/auth/password", middleware.TicketAgentAuth(""), controller.TicketAgentChangePassword)
			ticketConsoleRoute.GET("/counts", middleware.TicketAgentAuth(""), controller.GetStaffTicketCounts)
			ticketConsoleRoute.GET("/tickets", middleware.TicketAgentAuth(""), controller.ListStaffTickets)
			ticketConsoleRoute.POST("/tickets", middleware.TicketAgentAuth(model.TicketPermReply), controller.CreateStaffTicket)
			ticketConsoleRoute.GET("/tickets/:id", middleware.TicketAgentAuth(""), controller.GetStaffTicket)
			ticketConsoleRoute.POST("/tickets/:id/messages", middleware.TicketAgentAuth(model.TicketPermReply), controller.ReplyStaffTicket)
			ticketConsoleRoute.PUT("/tickets/:id/assign", middleware.TicketAgentAuth(model.TicketPermAssign), controller.AssignStaffTicket)
			ticketConsoleRoute.PUT("/tickets/:id/status", middleware.TicketAgentAuth(model.TicketPermClose), controller.SetStaffTicketStatus)
			ticketConsoleRoute.PUT("/tickets/:id/archive", middleware.TicketAgentAuth(model.TicketPermClose), controller.ArchiveStaffTicket)
			ticketConsoleRoute.GET("/attachments/:attachmentId", middleware.TicketAgentAuth(""), controller.GetTicketAgentAttachment)
			ticketConsoleRoute.POST("/uploads", middleware.TicketAgentAuth(model.TicketPermReply), controller.UploadTicketAgentAttachment)
			ticketConsoleRoute.GET("/users", middleware.TicketAgentAuth(""), controller.SearchTicketUsers)
			ticketConsoleRoute.GET("/settings", middleware.TicketAgentAuth(""), controller.GetTicketSettings)
			ticketConsoleRoute.PUT("/settings", middleware.TicketAgentAuth(model.TicketPermSettings), controller.UpdateTicketSettings)

			ticketAgentRoute := ticketConsoleRoute.Group("/agents", middleware.TicketAgentAuth(model.TicketPermAgents))
			{
				ticketAgentRoute.GET("", controller.ListTicketAgents)
				ticketAgentRoute.POST("", controller.CreateTicketAgent)
				ticketAgentRoute.PUT("/:id", controller.UpdateTicketAgent)
				ticketAgentRoute.DELETE("/:id", controller.DeleteTicketAgent)
				ticketAgentRoute.PUT("/:id/password", controller.ResetTicketAgentPassword)
			}
		}
		handlePermissionRoute(apiRouter.Group("", middleware.DisableCache(), middleware.AdminAuth()), http.MethodGet, "/audit", authz.AuditRead, controller.GetAuditLogs)
		apiRouter.GET("/audit/self", middleware.DisableCache(), middleware.UserAuth(), controller.GetAuditLogs)
		logRoute := apiRouter.Group("/log")
		logRoute.GET("/", middleware.AdminAuth(), controller.GetAllLogs)
		logRoute.GET("/stat", middleware.AdminAuth(), controller.GetLogsStat)
		logRoute.GET("/self/stat", middleware.UserAuth(), controller.GetLogsSelfStat)
		logRoute.GET("/channel_affinity_usage_cache", middleware.AdminAuth(), controller.GetChannelAffinityUsageCacheStats)
		logRoute.GET("/search", middleware.AdminAuth(), controller.SearchAllLogs)
		logRoute.GET("/self", middleware.UserAuth(), controller.GetUserLogs)
		logRoute.GET("/export", middleware.AdminAuth(), controller.ExportAllLogs)
		logRoute.GET("/self/export", middleware.UserAuth(), controller.ExportUserLogs)
		logRoute.GET("/self/search", middleware.UserAuth(), middleware.SearchRateLimit(), controller.SearchUserLogs)

		systemTaskRoute := apiRouter.Group("/system-task")
		systemTaskRoute.Use(middleware.RootAuth())
		{
			systemTaskRoute.POST("/log-cleanup", controller.CreateLogCleanupSystemTask)
			systemTaskRoute.GET("/list", controller.ListSystemTasks)
			systemTaskRoute.DELETE("/history", controller.DeleteSystemTaskHistory)
			systemTaskRoute.GET("/current", controller.GetCurrentSystemTask)
			systemTaskRoute.GET("/:task_id", controller.GetSystemTask)
		}
		systemInfoRoute := apiRouter.Group("/system-info")
		systemInfoRoute.Use(middleware.RootAuth())
		{
			systemInfoRoute.GET("/instances", controller.ListSystemInstances)
			systemInfoRoute.GET("/sync", controller.GetNodeSync)
			systemInfoRoute.DELETE("/stale-instances", controller.DeleteStaleSystemInstances)
			systemInfoRoute.DELETE("/instances/:node_name", controller.DeleteStaleSystemInstance)
		}

		dataRoute := apiRouter.Group("/data")
		dataRoute.GET("/perf-metrics/summary", middleware.DisableCache(), middleware.AdminAuth(), controller.GetDashboardPerfMetricsSummary)
		dataRoute.GET("/", middleware.AdminAuth(), controller.GetAllQuotaDates)
		dataRoute.GET("/users", middleware.AdminAuth(), controller.GetQuotaDatesByUser)
		dataRoute.GET("/self", middleware.UserAuth(), controller.GetUserQuotaDates)
		dataRoute.GET("/flow", middleware.AdminAuth(), controller.GetAllFlowQuotaDates)
		dataRoute.GET("/flow/self", middleware.UserAuth(), controller.GetUserFlowQuotaDates)

		logRoute.Use(middleware.CORS(), middleware.CriticalRateLimit())
		{
			logRoute.GET("/token", middleware.TokenAuthReadOnly(), controller.GetLogByKey)
		}
		groupRoute := apiRouter.Group("/group")
		groupRoute.Use(middleware.AdminAuth())
		{
			groupRoute.GET("/", controller.GetGroups)
		}

		prefillGroupRoute := apiRouter.Group("/prefill_group")
		prefillGroupRoute.Use(middleware.AdminAuth())
		{
			prefillGroupRoute.GET("/", controller.GetPrefillGroups)
			prefillGroupRoute.POST("/", controller.CreatePrefillGroup)
			prefillGroupRoute.PUT("/", controller.UpdatePrefillGroup)
			prefillGroupRoute.DELETE("/:id", controller.DeletePrefillGroup)
		}

		mjRoute := apiRouter.Group("/mj")
		mjRoute.GET("/self", middleware.UserAuth(), controller.GetUserMidjourney)
		mjRoute.GET("/", middleware.AdminAuth(), controller.GetAllMidjourney)

		taskRoute := apiRouter.Group("/task")
		{
			taskRoute.GET("/self", middleware.UserAuth(), controller.GetUserTask)
			taskRoute.GET("", middleware.AdminAuth(), controller.GetAllTask)
			taskRoute.GET("/:task_id/artifacts", middleware.UserAuth(), controller.GetDashboardTaskArtifacts)
		}

		vendorRoute := apiRouter.Group("/vendors")
		vendorRoute.Use(middleware.AdminAuth())
		{
			vendorRoute.POST("/operations/preview", controller.PreviewVendorOperation)
			vendorRoute.POST("/operations", controller.ApplyVendorOperation)
			vendorRoute.GET("/", controller.GetAllVendors)
			vendorRoute.GET("/search", controller.SearchVendors)
			vendorRoute.GET("/:id", controller.GetVendorMeta)
			vendorRoute.POST("/", controller.CreateVendorMeta)
			vendorRoute.PUT("/", controller.UpdateVendorMeta)
			vendorRoute.DELETE("/:id", controller.DeleteVendorMeta)
		}

		modelsRoute := apiRouter.Group("/models")
		modelsRoute.Use(middleware.AdminAuth())
		{
			modelsRoute.GET("/sync_upstream/preview", controller.SyncUpstreamPreview)
			modelsRoute.POST("/sync_upstream", controller.SyncUpstreamModels)
			modelsRoute.POST("/delete", controller.BatchDeleteModelMeta)
			modelsRoute.GET("/missing", controller.GetMissingModels)
			modelsRoute.GET("/square_usage", controller.GetModelSquareUsage)
			modelsRoute.GET("/", controller.GetAllModelsMeta)
			modelsRoute.GET("/search", controller.SearchModelsMeta)
			modelsRoute.GET("/:id", controller.GetModelMeta)
			modelsRoute.POST("/", controller.CreateModelMeta)
			modelsRoute.PUT("/", controller.UpdateModelMeta)
			modelsRoute.DELETE("/:id", controller.DeleteModelMeta)
		}

		// Deployments (model deployment management)
		deploymentsRoute := apiRouter.Group("/deployments")
		deploymentsRoute.Use(middleware.AdminAuth())
		{
			deploymentsRoute.GET("/settings", controller.GetModelDeploymentSettings)
			deploymentsRoute.POST("/settings/test-connection", controller.TestIoNetConnection)
			deploymentsRoute.GET("/", controller.GetAllDeployments)
			deploymentsRoute.GET("/search", controller.SearchDeployments)
			deploymentsRoute.POST("/test-connection", controller.TestIoNetConnection)
			deploymentsRoute.GET("/hardware-types", controller.GetHardwareTypes)
			deploymentsRoute.GET("/locations", controller.GetLocations)
			deploymentsRoute.GET("/available-replicas", controller.GetAvailableReplicas)
			deploymentsRoute.POST("/price-estimation", controller.GetPriceEstimation)
			deploymentsRoute.GET("/check-name", controller.CheckClusterNameAvailability)
			deploymentsRoute.POST("/", controller.CreateDeployment)

			deploymentsRoute.GET("/:id", controller.GetDeployment)
			deploymentsRoute.GET("/:id/logs", controller.GetDeploymentLogs)
			deploymentsRoute.GET("/:id/containers", controller.ListDeploymentContainers)
			deploymentsRoute.GET("/:id/containers/:container_id", controller.GetContainerDetails)
			deploymentsRoute.PUT("/:id", controller.UpdateDeployment)
			deploymentsRoute.PUT("/:id/name", controller.UpdateDeploymentName)
			deploymentsRoute.POST("/:id/extend", controller.ExtendDeployment)
			deploymentsRoute.DELETE("/:id", controller.DeleteDeployment)
		}
	}
}
