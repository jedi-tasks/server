package repository

import (
	"context"

	userModel "server/internal/modules/user/model"
	"server/internal/modules/user/repository/deviceDDL"

	sq "github.com/Masterminds/squirrel"
)

// CreateDevice Создает новый девайс для пользователя
func (r *UserRepository) CreateDevice(ctx context.Context, req userModel.Device) error {
	ctx, span := tracer.Start(ctx, "CreateDevice")
	defer span.End()

	return r.db.Exec(ctx, sq.
		Insert(deviceDDL.Table).
		SetMap(map[string]any{
			deviceDDL.ColumnID:                  req.ID,
			deviceDDL.ColumnRefreshToken:        req.RefreshToken,
			deviceDDL.ColumnDeviceID:            req.DeviceID,
			deviceDDL.ColumnUserID:              req.UserID,
			deviceDDL.ColumnDeviceOSName:        req.NameOS,
			deviceDDL.ColumnDeviceOSVersion:     req.VersionOS,
			deviceDDL.ColumnDeviceName:          req.DeviceName,
			deviceDDL.ColumnDeviceModelName:     req.ModelName,
			deviceDDL.ColumnDeviceIPAddress:     req.IPAddress,
			deviceDDL.ColumnDeviceUserAgent:     req.UserAgent,
			deviceDDL.ColumnApplicationBundleID: req.BundleID,
			deviceDDL.ColumnApplicationVersion:  req.Version,
			deviceDDL.ColumnApplicationBuild:    req.Build,
			deviceDDL.ColumnIsStateless:         req.Stateless,
		}),
	)
}
