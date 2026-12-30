//go:build functional

package functional_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bruli-lab/watersystem-agent/internal/demo"
)

func TestInforme(t *testing.T) {
	run := func(t *testing.T, ntfyURL, topic, influxToken string) (string, error) {
		t.Helper()
		cmd := command(t.Context(), "informe", influxToken)
		cmd.Env = append(cmd.Env, "NTFY_URL="+ntfyURL, "NTFY_TOPIC="+topic,
			"NTFY_USER="+demo.ReaderUser, "NTFY_PASSWORD="+demo.LocalPassword)
		output, err := cmd.CombinedOutput()
		return string(output), err
	}
	published := func(t *testing.T, topic string) (title, message string) {
		t.Helper()
		request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, demo.NtfyURL+"/"+topic+"/json?poll=1", http.NoBody)
		require.NoError(t, err)
		response, err := http.DefaultClient.Do(request)
		require.NoError(t, err)
		defer func() { require.NoError(t, response.Body.Close()) }()
		var notification struct{ Title, Message string }
		require.NoError(t, json.NewDecoder(response.Body).Decode(&notification))
		return notification.Title, notification.Message
	}

	t.Run(`Given a day with waterings,
	when informe runs,
	then the notification explains both zones`, func(t *testing.T) {
		output, err := run(t, demo.NtfyURL, "day", readOnlyToken)
		require.NoError(t, err, output)
		title, message := published(t, "day")
		require.Equal(t, "Saó: hi ha avisos", title)
		require.Contains(t, message, "27 s, decidit pel model")
		require.Contains(t, message, "20 s, origen no registrat")
		require.Contains(t, message, "Ha plogut")
		require.Contains(t, message, "Previsió per a 24 h")
	})
	t.Run(`Given a wrong token,
	when informe runs,
	then the notification says that the data could not be read`, func(t *testing.T) {
		output, err := run(t, demo.NtfyURL, "unread", "wrong")
		require.NoError(t, err, output)
		require.Contains(t, output, "without some data")
		_, message := published(t, "unread")
		require.Contains(t, message, "No he pogut llegir les dades")
		require.NotContains(t, message, "Sense regs")
	})
	t.Run(`Given a ntfy server that does not answer,
	when informe runs,
	then it fails so that the job is retried`, func(t *testing.T) {
		_, err := run(t, "http://127.0.0.1:1", "down", readOnlyToken)
		require.Error(t, err)
	})
}
