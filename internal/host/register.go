package host

import (
	"github.com/golemwx/frame/internal/util"

	sdkcdn "github.com/golemwx/sdk/business/cdn"
	sdkchatroom "github.com/golemwx/sdk/business/chatroom"
	sdkcontact "github.com/golemwx/sdk/business/contact"
	sdkfavorite "github.com/golemwx/sdk/business/favorite"
	sdklabel "github.com/golemwx/sdk/business/label"
	sdkmessage "github.com/golemwx/sdk/business/message"
	sdkframe "github.com/golemwx/sdk/frame"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Register 将六类业务注册到唯一的 SDK Services
func Register(
	contacts sdkcontact.Ability,
	rooms sdkchatroom.Ability,
	messages sdkmessage.Ability,
	media sdkcdn.Ability,
	favorites sdkfavorite.Ability,
	labels sdklabel.Ability,
) (*sdkframe.Services, error) {
	if util.IsNil(contacts) || util.IsNil(rooms) || util.IsNil(messages) || util.IsNil(media) || util.IsNil(favorites) || util.IsNil(labels) {
		return nil, status.Error(codes.InvalidArgument, "六类宿主业务实现均不能为空")
	}

	services, err := sdkframe.NewServices(contacts, rooms, messages, media, favorites, labels)
	if err != nil {
		return nil, err
	}

	return services, nil
}
