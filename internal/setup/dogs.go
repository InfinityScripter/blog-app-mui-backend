package setup

import (
	"context"
	"time"
	// The server may have no list of time zones.
	_ "time/tzdata"

	"go.uber.org/zap"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/telegram"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/webpush"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/dogs"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/handlers/dogs"
	dogsrepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/dogs"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/dogsbooking"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/dogsbot"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/dogsmessages"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/dogsnotifier"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/workers"
)

const (
	remindersDelay    = 45 * time.Second
	remindersInterval = 15 * time.Minute
)

func (c *container) registerDogs() error {
	options := c.config.Dogs

	messages, err := dogsmessages.New(options, c.logger)
	if err != nil {
		return err
	}

	repository := dogsrepo.New(c.dogsDB)
	telegramClient := telegram.New(c.config.Clients.Telegram.BaseURL, options.TelegramBotToken)
	notifier := dogsnotifier.New(dogsnotifier.Options{
		Repository:   repository,
		Messages:     messages,
		Mailer:       c.mailer,
		Telegram:     telegramClient,
		WebPush:      webpush.New(options),
		OwnerChatIDs: options.OwnerTelegramID,
		Logger:       c.logger,
	})
	c.background = append(c.background, notifier)

	booking := dogsbooking.New(repository, notifier)
	bot := dogsbot.New(repository, messages, telegramClient, c.logger)

	if options.RemindersEnabled {
		c.workers.Add(workers.Job{
			Name:     "dogs reminders",
			Delay:    remindersDelay,
			Interval: remindersInterval,
			Run: func(ctx context.Context) error {
				sent, err := booking.SendReminders(ctx)
				if sent > 0 {
					c.logger.Info("Reminders about dog training are sent", zap.Int("count", sent))
				}

				return err
			},
		})
	}

	return c.mount(api.Handlers{
		DogsSettingsPublicGetHandler:             dogs.NewDogsSettingsPublicGetHandler(c.settingsService),
		DogsBookingSlotsGetHandler:               dogs.NewDogsBookingSlotsGetHandler(booking),
		DogsBookingRequestsPostHandler:           dogs.NewDogsBookingRequestsPostHandler(booking),
		DogsBookingClientTokenGetHandler:         dogs.NewDogsBookingClientTokenGetHandler(booking),
		DogsBookingClientTokenCancelPatchHandler: dogs.NewDogsBookingClientTokenCancelPatchHandler(booking),
		DogsPushVapidPublicKeyGetHandler:         dogs.NewDogsPushVapidPublicKeyGetHandler(options.VAPIDPublicKey),
		DogsPushSubscribePostHandler:             dogs.NewDogsPushSubscribePostHandler(booking),
		DogsPushUnsubscribePostHandler:           dogs.NewDogsPushUnsubscribePostHandler(booking),
		DogsTelegramWebhookPostHandler:           dogs.NewDogsTelegramWebhookPostHandler(bot, options.TelegramWebhookSecret),
		DogsInternalRemindersGetHandler:          dogs.NewDogsInternalRemindersGetHandler(booking, options.RemindersSecret),
		DogsInternalRemindersPostHandler:         dogs.NewDogsInternalRemindersPostHandler(booking, options.RemindersSecret),
		DogsAdminLoginPostHandler:                dogs.NewDogsAdminLoginPostHandler(c.dogsAdminService),
		DogsAdminSettingsGetHandler:              dogs.NewDogsAdminSettingsGetHandler(c.settingsService),
		DogsAdminSettingsPatchHandler:            dogs.NewDogsAdminSettingsPatchHandler(c.settingsService, c.auditService),
		DogsAdminSlotsGetHandler:                 dogs.NewDogsAdminSlotsGetHandler(booking),
		DogsAdminSlotsPostHandler:                dogs.NewDogsAdminSlotsPostHandler(booking),
		DogsAdminSlotsBatchPostHandler:           dogs.NewDogsAdminSlotsBatchPostHandler(booking),
		DogsAdminSlotsIdPatchHandler:             dogs.NewDogsAdminSlotsIDPatchHandler(booking),
		DogsAdminSlotsIdDeleteHandler:            dogs.NewDogsAdminSlotsIDDeleteHandler(booking),
		DogsAdminBookingsGetHandler:              dogs.NewDogsAdminBookingsGetHandler(booking),
		DogsAdminBookingsIdPatchHandler:          dogs.NewDogsAdminBookingsIDPatchHandler(booking),
		DogsAdminBookingsIdDeleteHandler:         dogs.NewDogsAdminBookingsIDDeleteHandler(booking),
	})
}
