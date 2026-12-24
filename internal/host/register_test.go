package host

import (
	"context"
	"testing"

	sdkcdn "github.com/golemwx/sdk/business/cdn"
	sdkchatroom "github.com/golemwx/sdk/business/chatroom"
	sdkcontact "github.com/golemwx/sdk/business/contact"
	sdkfavorite "github.com/golemwx/sdk/business/favorite"
	sdklabel "github.com/golemwx/sdk/business/label"
	sdkmessage "github.com/golemwx/sdk/business/message"
	sdkminiapp "github.com/golemwx/sdk/business/miniapp"
	sdkmoments "github.com/golemwx/sdk/business/moments"
	sdkofficial "github.com/golemwx/sdk/business/official"
	sdkpayment "github.com/golemwx/sdk/business/payment"
	sdkuser "github.com/golemwx/sdk/business/user"
	sdkframe "github.com/golemwx/sdk/frame"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type registrationInputs struct {
	contacts  sdkcontact.Ability
	rooms     sdkchatroom.Ability
	messages  sdkmessage.Ability
	media     sdkcdn.Ability
	favorites sdkfavorite.Ability
	labels    sdklabel.Ability
	miniapps  sdkminiapp.Ability
	moments   sdkmoments.Ability
	officials sdkofficial.Ability
	payments  sdkpayment.Ability
	users     sdkuser.Ability
}

func validRegistrationInputs() registrationInputs {
	return registrationInputs{
		contacts:  &testContact{},
		rooms:     &testChatroom{},
		messages:  &testMessage{},
		media:     &testCDN{},
		favorites: &testFavorite{},
		labels:    &testLabel{},
		miniapps:  &testMiniapp{},
		moments:   &testMoments{},
		officials: &testOfficial{},
		payments:  &testPayment{},
		users:     &testUser{},
	}
}

func (inputs registrationInputs) register() (*sdkframe.Services, error) {
	return Register(
		inputs.contacts, inputs.rooms, inputs.messages, inputs.media, inputs.favorites, inputs.labels,
		inputs.miniapps, inputs.moments, inputs.officials, inputs.payments, inputs.users,
	)
}

func TestRegister(t *testing.T) {
	var nilContact *testContact
	var nilChatroom *testChatroom
	var nilMessage *testMessage
	var nilCDN *testCDN
	var nilFavorite *testFavorite
	var nilLabel *testLabel
	var nilMiniapp *testMiniapp
	var nilMoments *testMoments
	var nilOfficial *testOfficial
	var nilPayment *testPayment
	var nilUser *testUser
	for _, test := range []struct {
		name   string
		mutate func(*registrationInputs)
	}{
		{name: "nil contact", mutate: func(inputs *registrationInputs) { inputs.contacts = nil }},
		{name: "typed nil contact", mutate: func(inputs *registrationInputs) { inputs.contacts = nilContact }},
		{name: "nil chatroom", mutate: func(inputs *registrationInputs) { inputs.rooms = nil }},
		{name: "typed nil chatroom", mutate: func(inputs *registrationInputs) { inputs.rooms = nilChatroom }},
		{name: "nil message", mutate: func(inputs *registrationInputs) { inputs.messages = nil }},
		{name: "typed nil message", mutate: func(inputs *registrationInputs) { inputs.messages = nilMessage }},
		{name: "nil CDN", mutate: func(inputs *registrationInputs) { inputs.media = nil }},
		{name: "typed nil CDN", mutate: func(inputs *registrationInputs) { inputs.media = nilCDN }},
		{name: "nil favorite", mutate: func(inputs *registrationInputs) { inputs.favorites = nil }},
		{name: "typed nil favorite", mutate: func(inputs *registrationInputs) { inputs.favorites = nilFavorite }},
		{name: "nil label", mutate: func(inputs *registrationInputs) { inputs.labels = nil }},
		{name: "typed nil label", mutate: func(inputs *registrationInputs) { inputs.labels = nilLabel }},
		{name: "nil miniapp", mutate: func(inputs *registrationInputs) { inputs.miniapps = nil }},
		{name: "typed nil miniapp", mutate: func(inputs *registrationInputs) { inputs.miniapps = nilMiniapp }},
		{name: "nil moments", mutate: func(inputs *registrationInputs) { inputs.moments = nil }},
		{name: "typed nil moments", mutate: func(inputs *registrationInputs) { inputs.moments = nilMoments }},
		{name: "nil official", mutate: func(inputs *registrationInputs) { inputs.officials = nil }},
		{name: "typed nil official", mutate: func(inputs *registrationInputs) { inputs.officials = nilOfficial }},
		{name: "nil payment", mutate: func(inputs *registrationInputs) { inputs.payments = nil }},
		{name: "typed nil payment", mutate: func(inputs *registrationInputs) { inputs.payments = nilPayment }},
		{name: "nil user", mutate: func(inputs *registrationInputs) { inputs.users = nil }},
		{name: "typed nil user", mutate: func(inputs *registrationInputs) { inputs.users = nilUser }},
	} {
		t.Run(test.name, func(t *testing.T) {
			inputs := validRegistrationInputs()
			test.mutate(&inputs)
			services, err := inputs.register()
			if services != nil || status.Code(err) != codes.InvalidArgument {
				t.Fatalf("Register() = (%v, %v), want nil services and InvalidArgument", services, err)
			}
		})
	}

	t.Run("registers all abilities once", func(t *testing.T) {
		services, err := validRegistrationInputs().register()
		if err != nil {
			t.Fatalf("Register() error = %v", err)
		}
		if services == nil {
			t.Fatal("Register() services = nil")
		}
	})

	t.Run("reports duplicate existing abilities", func(t *testing.T) {
		shared := &testFavoriteAndLabel{}
		inputs := validRegistrationInputs()
		inputs.favorites = shared
		inputs.labels = shared
		_, err := inputs.register()
		if status.Code(err) != codes.AlreadyExists {
			t.Fatalf("Register() error = %v, want AlreadyExists", err)
		}
	})

	t.Run("reports duplicate new abilities", func(t *testing.T) {
		shared := &testMiniappAndMoments{}
		inputs := validRegistrationInputs()
		inputs.miniapps = shared
		inputs.moments = shared
		_, err := inputs.register()
		if status.Code(err) != codes.AlreadyExists {
			t.Fatalf("Register() error = %v, want AlreadyExists", err)
		}
	})
}

func TestRegisterRejectsCoreProtocolServices(t *testing.T) {
	_, err := sdkframe.NewServices(coreProtocolService{})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("NewServices(core protocol service) error = %v，期望 InvalidArgument", err)
	}
}

type coreProtocolService struct{}

func (coreProtocolService) Login(context.Context) error  { return nil }
func (coreProtocolService) Sync(context.Context) error   { return nil }
func (coreProtocolService) Report(context.Context) error { return nil }

type testContact struct {
	sdkcontact.Ability
}

type testChatroom struct {
	sdkchatroom.Ability
}

type testMessage struct {
	sdkmessage.Ability
}

type testCDN struct {
	sdkcdn.Ability
}

type testFavorite struct {
	sdkfavorite.Ability
}

type testLabel struct {
	sdklabel.Ability
}

type testMiniapp struct {
	sdkminiapp.Ability
}

type testMoments struct {
	sdkmoments.Ability
}

type testOfficial struct {
	sdkofficial.Ability
}

type testPayment struct {
	sdkpayment.Ability
}

type testUser struct {
	sdkuser.Ability
}

type testFavoriteAndLabel struct {
	testFavorite
	testLabel
}

type testMiniappAndMoments struct {
	testMiniapp
	testMoments
}
