//
// Copyright (c) 2026-2027 Holger de Carne
// SPDX-License-Identifier: MIT
//
// This software may be modified and distributed under the terms
// of the MIT license. See the LICENSE file for details.

package webhook

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/tdrn-org/go-notify"
)

const Name string = "webhook"

type Config interface {
	GetClient() (*http.Client, error)
	GetWebhookURL() (*url.URL, error)
	GetTimeout() (time.Duration, error)
}

type StaticConfig struct {
	Client     *http.Client
	WebhookURL *url.URL
	Timeout    time.Duration
}

func (c *StaticConfig) GetClient() (*http.Client, error) {
	return c.Client, nil
}

func (c *StaticConfig) GetWebhookURL() (*url.URL, error) {
	return c.WebhookURL, nil
}

func (c *StaticConfig) GetTimeout() (time.Duration, error) {
	return c.Timeout, nil
}

type PayloadFactory struct {
	client     *http.Client
	webhookURL *url.URL
	timeout    time.Duration
	logger     *slog.Logger
}

func NewPayloadFactory(config Config) (*PayloadFactory, error) {
	client, err := config.GetClient()
	if err != nil {
		return nil, err
	}
	webhookURL, err := config.GetWebhookURL()
	if err != nil {
		return nil, err
	}
	timeout, err := config.GetTimeout()
	if err != nil {
		return nil, err
	}
	if client == nil {
		client = &http.Client{
			Timeout: timeout,
		}
	}
	factory := &PayloadFactory{
		client:     client,
		webhookURL: webhookURL,
		timeout:    timeout,
		logger:     slog.With(slog.String("transport", Name), slog.String("url", fmt.Sprintf("%s://%s", webhookURL.Scheme, webhookURL.Host))),
	}
	return factory, nil
}

type Headers [][2]string

func (f *PayloadFactory) NewJSONPayload(body any, headers Headers) *Payload {
	payload := &Payload{
		factory:   f,
		marshaler: &jsonBodyMarshaler{},
		body:      body,
		headers:   headers,
	}
	return payload
}

type Payload struct {
	factory   *PayloadFactory
	marshaler bodyMarshaler
	body      any
	headers   Headers
}

func (p *Payload) TransportName() string {
	return Name
}

func (p *Payload) Send(ctx context.Context, params any) error {
	body, err := p.marshaler.Marshal(p.body)
	if err != nil {
		return fmt.Errorf("failed to marshal Webhook body (cause: %w)", err)
	}
	body, err = notify.ExecuteTextTemplate(body, params)
	if err != nil {
		return fmt.Errorf("failed to prepare Webhook body (cause: %w)", err)
	}
	req, err := http.NewRequest(http.MethodPost, p.factory.webhookURL.String(), strings.NewReader(body))
	if err != nil {
		return fmt.Errorf("failed to create Webhook request (cause: %w)", err)
	}
	req.Header.Set("Content-Type", p.marshaler.ContentType())
	for _, header := range p.headers {
		req.Header.Set(header[0], header[1])
	}
	p.factory.logger.Info("invoking Webhook...")
	rsp, err := p.factory.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to process Webhook request (cause: %w)", err)
	}
	if rsp.StatusCode < 200 || 299 < rsp.StatusCode {
		return fmt.Errorf("failed to invoke Webhook (status: %s)", rsp.Status)
	}
	p.factory.logger.Debug("Webhook invoked", slog.String("status", rsp.Status))
	return nil
}
