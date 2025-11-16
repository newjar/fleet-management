package internal

import (
	"context"
	"errors"
	"fleet-management/services/api/internal/model"

	"github.com/jackc/pgx/v5"
)

func (vs *vehicleService) getLastVehicleLocationFromDB(
	ctx context.Context,
	vehicleId string,
) (*model.VehicleLocation, error) {
	locCh := make(chan *model.VehicleLocation)

	go vs.asyncGetLastVehicleLocationFromDB(ctx, vehicleId, locCh)

	select {
	case <-ctx.Done():
		vs.logger.Error().Err(ctx.Err()).
			Msgf("getLastVehicleLocationFromDB - %s", vehicleId)
		return nil, ctx.Err()

	case loc, ok := <-locCh:
		if !ok {
			return nil, nil
		}
		return loc, nil
	}
}

func (vs *vehicleService) asyncGetLastVehicleLocationFromDB(
	ctx context.Context,
	vehicleId string,
	ch chan<- *model.VehicleLocation,
) {
	defer close(ch)

	const query = `
		SELECT
			vehicle_id,
			latitude,
			longitude,
			"timestamp"
		FROM vehicle_locations
		WHERE vehicle_id = $1
		ORDER BY "timestamp" DESC
		LIMIT 1
	`

	row := vs.db.QueryRow(ctx, query, vehicleId)

	result := new(model.VehicleLocation)
	if err := row.Scan(
		&result.VehicleID,
		&result.Latitude,
		&result.Longitude,
		&result.Timestamp,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return
		}

		vs.logger.Warn().
			Err(err).
			Str("vehicle_id", vehicleId).
			Msg("caught error while query last vehicle location")
		return
	}

	ch <- result
}

func (vs *vehicleService) asyncGetVehicleHistoryFromDB(
	ctx context.Context,
	vehicleId string,
	start, end int64,
	ch chan<- []*model.VehicleLocation,
) {
	defer close(ch)

	const query = `
		SELECT vehicle_id, latitude, longitude, "timestamp"
		FROM vehicle_locations
		WHERE vehicle_id = $1
		  AND "timestamp" >= $2
		  AND "timestamp" <= $3
		ORDER BY "timestamp" ASC
	`

	rows, err := vs.db.Query(ctx, query, vehicleId, start, end)
	if err != nil {
		vs.logger.Error().Err(err).Msg("error querying history")
		return
	}
	defer rows.Close()

	result := make([]*model.VehicleLocation, 0)

	for rows.Next() {
		loc := new(model.VehicleLocation)
		if err := rows.Scan(
			&loc.VehicleID,
			&loc.Latitude,
			&loc.Longitude,
			&loc.Timestamp,
		); err != nil {
			vs.logger.Error().Err(err).Msg("failed scanning row")
			continue
		}
		result = append(result, loc)
	}

	if rows.Err() != nil {
		vs.logger.Error().Err(rows.Err()).Msg("row iteration error")
		return
	}

	ch <- result
}

func (vs *vehicleService) getVehicleHistoryFromDB(
	ctx context.Context,
	vehicleId string,
	start, end int64,
) ([]*model.VehicleLocation, error) {

	historyCh := make(chan []*model.VehicleLocation)

	go vs.asyncGetVehicleHistoryFromDB(ctx, vehicleId, start, end, historyCh)

	select {
	case <-ctx.Done():
		vs.logger.Error().Err(ctx.Err()).
			Msgf("getVehicleHistoryFromDB timeout for %s", vehicleId)
		return nil, ctx.Err()

	case history, ok := <-historyCh:
		if !ok {
			return nil, nil
		}
		return history, nil
	}
}
