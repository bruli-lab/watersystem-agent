//go:build functional

package functional_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestConsulta(t *testing.T) {
	run := func(influxToken string, args ...string) (string, error) {
		output, err := command(t.Context(), "consulta", influxToken, args...).CombinedOutput()
		return string(output), err
	}

	t.Run(`Given a day with waterings,
	when consulta runs without arguments,
	then it explains both zones`, func(t *testing.T) {
		output, err := run(readOnlyToken)
		require.NoError(t, err, output)
		require.Contains(t, output, "27 s, humitat abans 50 %, decidit pel model (pessimistic moisture below 40), després 92 %")
		require.Contains(t, output, "20 s, humitat abans 39 %, origen no registrat")
		require.Contains(t, output, "Sensor sense lectures vàlides")
		require.Contains(t, output, "Pluja: primera detecció")
	})
	t.Run(`Given an unknown zone,
	when consulta runs,
	then it fails and names it`, func(t *testing.T) {
		output, err := run(readOnlyToken, "-zona", "Foo")
		require.Error(t, err)
		require.Contains(t, output, `"Foo"`)
	})
	t.Run(`Given a wrong token,
	when consulta runs,
	then it fails instead of saying that there are no data`, func(t *testing.T) {
		output, err := run("wrong")
		require.Error(t, err)
		require.NotContains(t, output, "Regs: cap")
	})
}
