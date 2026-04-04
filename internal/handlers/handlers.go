package handlers

import (
	"cm_subscriptions/internal/config"
	"cm_subscriptions/internal/models"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/sqs"
	"github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/prometheus/client_golang/prometheus"
)

var (
	sentMessagesCounter = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "sent_messages_total",
			Help: "Total number of sent messages",
		},
		[]string{"service"},
	)
)

func init() {
	prometheus.MustRegister(sentMessagesCounter)
}

func StartSQSPoller(cfg config.Config) {
	sess := session.Must(session.NewSession(&aws.Config{
		Region:      aws.String(cfg.AWSRegion),
		Credentials: credentials.NewStaticCredentials(cfg.AWSAccessKeyID, cfg.AWSSecretAccessKey, ""),
	}))

	sqsSvc := sqs.New(sess)

	for {
		result, err := sqsSvc.ReceiveMessage(&sqs.ReceiveMessageInput{
			QueueUrl:            aws.String(cfg.SQSQueueURL),
			MaxNumberOfMessages: aws.Int64(1),
			WaitTimeSeconds:     aws.Int64(20),
		})
		if err != nil {
			log.Printf("Error receiving message: %v", err)
			time.Sleep(10 * time.Second)
			continue
		}

		if len(result.Messages) > 0 {
			for _, message := range result.Messages {
				handleMessage(cfg, message)
				_, err := sqsSvc.DeleteMessage(&sqs.DeleteMessageInput{
					QueueUrl:      aws.String(cfg.SQSQueueURL),
					ReceiptHandle: message.ReceiptHandle,
				})
				if err != nil {
					log.Printf("Error deleting message: %v", err)
				}
			}
		}
	}
}

func handleMessage(cfg config.Config, message *sqs.Message) {
	var msg models.MessageToSend
	err := json.Unmarshal([]byte(*message.Body), &msg)
	if err != nil {
		log.Printf("Error unmarshaling message: %v", err)
		return
	}

	bot, err := tgbotapi.NewBotAPI(cfg.TelegramBotToken)
	if err != nil {
		log.Printf("Error creating Telegram bot: %v", err)
		return
	}

	tgMsg := tgbotapi.NewMessage(msg.TelegramId, msg.Message)

	if msg.MessageId != nil && msg.ChatId != nil {
		callbackData := fmt.Sprintf("o:%d:%d", *msg.MessageId, *msg.ChatId)
		btn := tgbotapi.NewInlineKeyboardButtonData("Показать оригинал", callbackData)
		keyboard := tgbotapi.NewInlineKeyboardMarkup(tgbotapi.NewInlineKeyboardRow(btn))
		tgMsg.ReplyMarkup = keyboard
	}

	_, err = bot.Send(tgMsg)
	if err != nil {
		log.Printf("Error sending message to Telegram: %v", err)
	} else {
		sentMessagesCounter.WithLabelValues(msg.Topic).Inc()
	}
}
