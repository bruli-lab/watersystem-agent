package demo

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"math"
	"net"
	"net/url"
	"time"

	influxdb "github.com/influxdata/influxdb-client-go/v2"
	"github.com/influxdata/influxdb-client-go/v2/api/write"
	"github.com/influxdata/influxdb-client-go/v2/domain"
	_ "github.com/lib/pq"
)

const (
	Org           = "home"
	Bucket        = "bonsai-data"
	InfluxURL     = "http://localhost:18086"
	NtfyURL       = "http://localhost:18088"
	PostgresHost  = "localhost"
	PostgresPort  = "15432"
	Database      = "watersystem_ml"
	ReaderUser    = "sao_lector"
	LocalPassword = "local-only"
	AdminToken    = "local-admin-token"
)

const (
	BigZone         = "Bonsai big"
	SmallZone       = "Bonsai small"
	bigVoltage      = "sensor.bonsai_big_bonsai_big_soil_moisture_voltage"
	smallVoltage    = "sensor.bonsai_small_bonsai_small_soil_moisture_voltage"
	valueField      = "value"
	zoneTag         = "zone"
	day             = 24 * time.Hour
	bigWateredAgo   = 8 * time.Hour
	smallWateredAgo = 12 * time.Hour
)

//go:embed *.sql
var migrations embed.FS

func SeedInflux(ctx context.Context, now time.Time) (string, error) {
	client := influxdb.NewClient(InfluxURL, AdminToken)
	defer client.Close()
	if err := client.WriteAPIBlocking(Org, Bucket).WritePoint(ctx, points(now)...); err != nil {
		return "", fmt.Errorf("error writing points: %w", err)
	}
	bucket, err := client.BucketsAPI().FindBucketByName(ctx, Bucket)
	if err != nil {
		return "", fmt.Errorf("error finding bucket: %w", err)
	}
	auth, err := client.AuthorizationsAPI().CreateAuthorizationWithOrgID(ctx, *bucket.OrgID, []domain.Permission{{
		Action:   domain.PermissionActionRead,
		Resource: domain.Resource{Type: domain.ResourceTypeBuckets, Id: bucket.Id, OrgID: bucket.OrgID},
	}})
	if err != nil {
		return "", fmt.Errorf("error creating read-only token: %w", err)
	}
	return *auth.Token, nil
}

type pointSet []*write.Point

func (p *pointSet) add(measurement string, tags map[string]string, fields map[string]any, at time.Time) {
	*p = append(*p, write.NewPoint(measurement, tags, fields, at))
}

func points(now time.Time) []*write.Point {
	var set pointSet
	addMoisture(&set, now)
	addWeather(&set, now)
	addWaterings(&set, now)
	return set
}

func addMoisture(set *pointSet, now time.Time) {
	for ago := day; ago > 0; ago -= 5 * time.Minute {
		at := now.Add(-ago)
		set.add(bigVoltage, nil, map[string]any{valueField: voltage(1.472, 1.300, dryingPercent(ago, 75, bigWateredAgo, 92))}, at)
		sensorSilent := ago > 4*time.Hour && ago <= 6*time.Hour
		if !sensorSilent {
			set.add(smallVoltage, nil, map[string]any{valueField: voltage(1.801, 1.350, dryingPercent(ago, 58, smallWateredAgo, 88))}, at)
		}
	}
	const looseWireVoltage = 0.02
	set.add(bigVoltage, nil, map[string]any{valueField: looseWireVoltage}, now.Add(-3*time.Hour-time.Minute))
}

func dryingPercent(ago time.Duration, initial float64, wateredAgo time.Duration, afterWatering float64) float64 {
	const lossPerHour = 1.6
	if ago < wateredAgo {
		return afterWatering - lossPerHour*(wateredAgo-ago).Hours()
	}
	return initial - lossPerHour*(day-ago).Hours()
}

func voltage(v40, v100, percent float64) float64 {
	return v100 + (v40-v100)*(100-percent)/60
}

func addWeather(set *pointSet, now time.Time) {
	terrace := map[string]string{"location": "terrace"}
	for ago := day; ago > 0; ago -= 10 * time.Minute {
		set.add("weather", terrace, map[string]any{
			"temperature": 11 + 5*math.Sin(ago.Hours()/24*2*math.Pi),
			"humidity":    65.0,
			"is_raining":  ago <= 2*time.Hour && ago > time.Hour,
		}, now.Add(-ago))
	}
	for hour := range 24 {
		set.add("forecast_v2", terrace, map[string]any{
			"temperature": 10.0, "relative_humidity": 70.0, "precipitation_probability": float64(hour),
		}, now.Truncate(time.Hour).Add(time.Duration(hour)*time.Hour))
	}
}

func addWaterings(set *pointSet, now time.Time) {
	set.add("logs", map[string]string{zoneTag: BigZone}, map[string]any{"seconds": 27}, now.Add(-bigWateredAgo))
	set.add("logs", map[string]string{zoneTag: SmallZone}, map[string]any{"seconds": 20}, now.Add(-smallWateredAgo))
	for ago := 2 * time.Hour; ago > time.Hour; ago -= 15 * time.Minute {
		set.add("watering_skipped", map[string]string{"reason": "raining"}, map[string]any{"count": 1}, now.Add(-ago))
	}
	set.add("watering_skipped", map[string]string{"reason": "above_max_threshold", zoneTag: BigZone},
		map[string]any{"count": 1, "moisture": 1.386}, now.Add(-30*time.Minute))
}

func SeedPostgres(ctx context.Context, now time.Time) error {
	dsn := url.URL{
		Scheme: "postgres", User: url.UserPassword("postgres", LocalPassword), Host: net.JoinHostPort(PostgresHost, PostgresPort),
		Path: Database, RawQuery: "sslmode=disable",
	}
	db, err := sql.Open("postgres", dsn.String())
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()
	files, err := fs.Glob(migrations, "*.sql")
	if err != nil {
		return err
	}
	for _, name := range files {
		script, err := migrations.ReadFile(name)
		if err != nil {
			return err
		}
		if _, err := db.ExecContext(ctx, string(script)); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	at := now.Add(-bigWateredAgo + 4*time.Second)
	_, err = db.ExecContext(ctx, `
INSERT INTO model_predictions (id, created_at, zone, should_water, predicted_seconds, decision_reason, moisture_before,
  watering_executed, validation_at, validation_status, moisture_after, target_moisture, reached_target, validate_after)
VALUES (gen_random_uuid(), $1, 'Bonsai big', true, 27.4, 'pessimistic moisture below 40', 1.443,
  true, $2, 'success', 1.323, 1.329, true, $2)`, at, at.Add(15*time.Minute))
	if err != nil {
		return fmt.Errorf("error inserting prediction: %w", err)
	}
	_, err = db.ExecContext(ctx, "CREATE ROLE "+ReaderUser+" LOGIN PASSWORD '"+LocalPassword+"';"+
		"GRANT SELECT ON model_predictions TO "+ReaderUser)
	return err
}
