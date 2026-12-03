package user

import (
	"context"
	"net/http"

	"github.com/golemwx/frame/internal/coreport"
)

// ReportMotion 保留设备类型和有符号步数，不省略零值
func (c *Client) ReportMotion(ctx context.Context, deviceID, deviceType string, stepCount int64) (coreport.UserUploadDeviceStepResult, error) {
	body := motionRequest{DeviceID: deviceID, DeviceType: deviceType, StepCount: stepCount}
	var result coreport.UserUploadDeviceStepResult
	if err := c.client.DoJSON(ctx, http.MethodPost, "/api/user/motion", nil, body, &result); err != nil {
		return result, err
	}
	return result, checkBase("user.ReportMotion", result.BaseResponse)
}
