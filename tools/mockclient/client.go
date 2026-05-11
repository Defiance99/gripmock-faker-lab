package mockclient

import (
	"context"
	crand "crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/bavix/gripmock/v3/pkg/sdk"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

const mockIDHeader = "x-mock-id"

type Client struct {
	mock            sdk.Mock
	defaultPriority int
	mu              sync.RWMutex
	registry        map[string]MockBinding
}

type StubBuilder struct {
	client   *Client
	service  string
	method   string
	input    proto.Message
	priority int
	mockID   string
}

type MockBinding struct {
	MockID   string
	Service  string
	Method   string
	Priority int
}

type runtimeT struct {
	ctx context.Context
}

func (r *runtimeT) Error(args ...any) {}
func (r *runtimeT) Fail()             {}
func (r *runtimeT) Context() context.Context {
	return r.ctx
}
func (r *runtimeT) Cleanup(func()) {}

func NewClient(addr string, opts ...Option) (*Client, error) {
	if strings.TrimSpace(addr) == "" {
		return nil, fmt.Errorf("grpc address is required")
	}

	cfg := defaultOptions()
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	rt := &runtimeT{ctx: cfg.ctx}
	sdkOpts := []sdk.Option{
		sdk.WithHealthCheckTimeout(cfg.healthTimeout),
	}

	if strings.TrimSpace(cfg.restURL) != "" {
		sdkOpts = append(sdkOpts, sdk.WithRemote(addr, cfg.restURL))
	} else {
		sdkOpts = append(sdkOpts, sdk.Remote(addr))
	}

	if strings.TrimSpace(cfg.session) != "" {
		sdkOpts = append(sdkOpts, sdk.WithSession(cfg.session))
	}

	mock, err := sdk.Run(rt, sdkOpts...)
	if err != nil {
		return nil, fmt.Errorf("run gripmock remote sdk: %w", err)
	}

	return &Client{
		mock:            mock,
		defaultPriority: cfg.defaultPriority,
		registry:        make(map[string]MockBinding),
	}, nil
}

func (c *Client) Close() error {
	if c == nil || c.mock == nil {
		return nil
	}

	return c.mock.Close()
}

func (c *Client) For(service, method string) *StubBuilder {
	return &StubBuilder{
		client:   c,
		service:  strings.TrimSpace(service),
		method:   strings.TrimSpace(method),
		priority: c.defaultPriority,
	}
}

func (c *Client) Lookup(mockID string) (MockBinding, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	v, ok := c.registry[mockID]
	return v, ok
}

func MockIDHeader() string {
	return mockIDHeader
}

// BindContext attaches mock-id metadata to outgoing gRPC context.
// Use this helper before calling the real gRPC method.
func BindContext(ctx context.Context, mockID string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}

	if strings.TrimSpace(mockID) == "" {
		return ctx
	}

	return metadata.AppendToOutgoingContext(ctx, mockIDHeader, mockID)
}

func (b *StubBuilder) Input(req proto.Message) *StubBuilder {
	b.input = req
	return b
}

// MockID sets a custom identifier to bind stub and real method.
// If not set, Output() generates a random mockID automatically.
func (b *StubBuilder) MockID(mockID string) *StubBuilder {
	b.mockID = strings.TrimSpace(mockID)
	return b
}

func (b *StubBuilder) Priority(priority int) *StubBuilder {
	b.priority = priority
	return b
}

func (b *StubBuilder) Output(resp proto.Message) (string, error) {
	if b.client == nil || b.client.mock == nil {
		return "", fmt.Errorf("mock client is not initialized")
	}
	if b.service == "" || b.method == "" {
		return "", fmt.Errorf("service and method are required")
	}
	if b.input == nil {
		return "", fmt.Errorf("input message is required before output")
	}
	if resp == nil {
		return "", fmt.Errorf("output message is required")
	}

	mockID := b.mockID
	if mockID == "" {
		mockID = randomID()
	}

	inKV, err := protoToKVPairs(b.input)
	if err != nil {
		return "", fmt.Errorf("marshal input proto: %w", err)
	}

	outKV, err := protoToKVPairs(resp)
	if err != nil {
		return "", fmt.Errorf("marshal output proto: %w", err)
	}

	b.client.mock.
		Stub(b.service, b.method).
		Match(inKV...).
		WhenHeaders(sdk.HeaderEquals(mockIDHeader, mockID)).
		Return(outKV...).
		Priority(b.priority).
		Commit()

	b.client.mu.Lock()
	b.client.registry[mockID] = MockBinding{
		MockID:   mockID,
		Service:  b.service,
		Method:   b.method,
		Priority: b.priority,
	}
	b.client.mu.Unlock()

	return mockID, nil
}

func protoToKVPairs(msg proto.Message) ([]any, error) {
	raw, err := protojson.MarshalOptions{
		UseProtoNames:   true,
		EmitUnpopulated: false,
	}.Marshal(msg)
	if err != nil {
		return nil, err
	}

	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, err
	}

	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	kv := make([]any, 0, len(keys)*2)
	for _, k := range keys {
		kv = append(kv, k, m[k])
	}

	return kv, nil
}

func randomID() string {
	buf := make([]byte, 8)
	if _, err := crand.Read(buf); err != nil {
		return "mock_fallback"
	}

	return "mock_" + hex.EncodeToString(buf)
}
