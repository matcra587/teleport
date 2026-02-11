/*
 * Teleport
 * Copyright (C) 2026  Gravitational, Inc.
 *
 * This program is free software: you can redistribute it and/or modify
 * it under the terms of the GNU Affero General Public License as published by
 * the Free Software Foundation, either version 3 of the License, or
 * (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 * GNU Affero General Public License for more details.
 *
 * You should have received a copy of the GNU Affero General Public License
 * along with this program.  If not, see <http://www.gnu.org/licenses/>.
 */

package app

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/gravitational/teleport"
	"github.com/gravitational/teleport/lib/limiter"
)

func TestNewHTTPServer_WithLimiter(t *testing.T) {
	t.Parallel()

	c := &ConnectionsHandler{
		cfg: &ConnectionsHandlerConfig{
			ServiceComponent: teleport.ComponentApp,
			LimiterConfig: limiter.Config{
				Rates: []limiter.Rate{
					{
						Period:  time.Minute,
						Average: 1,
						Burst:   1,
					},
				},
			},
		},
	}

	srv, err := c.newHTTPServer("test-cluster")
	require.NoError(t, err)

	// First request should succeed (handled by the auth middleware,
	// which will fail auth but that comes after the limiter).
	rec := httptest.NewRecorder()
	srv.Handler.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	// The auth middleware will reject unauthenticated requests, but the
	// important thing is that the limiter did not block it (not 429).
	require.NotEqual(t, http.StatusTooManyRequests, rec.Code)

	// Second request should be rate-limited (429).
	rec = httptest.NewRecorder()
	srv.Handler.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	require.Equal(t, http.StatusTooManyRequests, rec.Code)
}

func TestNewHTTPServer_NoLimiter(t *testing.T) {
	t.Parallel()

	c := &ConnectionsHandler{
		cfg: &ConnectionsHandlerConfig{
			ServiceComponent: teleport.ComponentApp,
			// Zero-value LimiterConfig - no limits.
		},
	}

	srv, err := c.newHTTPServer("test-cluster")
	require.NoError(t, err)

	// Multiple requests should all pass through without rate limiting.
	for i := range 5 {
		rec := httptest.NewRecorder()
		srv.Handler.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
		require.NotEqual(t, http.StatusTooManyRequests, rec.Code,
			"request %d should not be rate-limited", i+1)
	}
}
