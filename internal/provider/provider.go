package provider

import (
	"context"
	"os"

	authzed "github.com/authzed/authzed-go/v1"
	"github.com/authzed/grpcutil"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type spicedbProvider struct {
	version string
}

type spicedbProviderModel struct {
	Endpoint types.String `tfsdk:"endpoint"`
	Token    types.String `tfsdk:"token"`
	Insecure types.Bool   `tfsdk:"insecure"`
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &spicedbProvider{version: version}
	}
}

func (p *spicedbProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "spicedb"
	resp.Version = p.version
}

func (p *spicedbProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages SpiceDB relationships.",
		Attributes: map[string]schema.Attribute{
			"endpoint": schema.StringAttribute{
				Optional:    true,
				Description: "SpiceDB gRPC endpoint (host:port). Defaults to the SPICEDB_ENDPOINT environment variable, then localhost:50051.",
			},
			"token": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "SpiceDB preshared key. Defaults to the SPICEDB_TOKEN environment variable.",
			},
			"insecure": schema.BoolAttribute{
				Optional:    true,
				Description: "Use plaintext gRPC instead of TLS. Defaults to the SPICEDB_INSECURE environment variable (\"true\"/\"false\"), then false.",
			},
		},
	}
}

func (p *spicedbProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config spicedbProviderModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	endpoint := os.Getenv("SPICEDB_ENDPOINT")
	if !config.Endpoint.IsNull() {
		endpoint = config.Endpoint.ValueString()
	}
	if endpoint == "" {
		endpoint = "localhost:50051"
	}

	token := os.Getenv("SPICEDB_TOKEN")
	if !config.Token.IsNull() {
		token = config.Token.ValueString()
	}
	if token == "" {
		resp.Diagnostics.AddAttributeError(
			path.Root("token"),
			"Missing SpiceDB token",
			"Set the token provider attribute or the SPICEDB_TOKEN environment variable.",
		)
		return
	}

	insecureConn := os.Getenv("SPICEDB_INSECURE") == "true"
	if !config.Insecure.IsNull() {
		insecureConn = config.Insecure.ValueBool()
	}

	var opts []grpc.DialOption
	if insecureConn {
		opts = append(opts,
			grpc.WithTransportCredentials(insecure.NewCredentials()),
			grpcutil.WithInsecureBearerToken(token),
		)
	} else {
		systemCerts, err := grpcutil.WithSystemCerts(grpcutil.VerifyCA)
		if err != nil {
			resp.Diagnostics.AddError("Failed to load system TLS certificates", err.Error())
			return
		}
		opts = append(opts, systemCerts, grpcutil.WithBearerToken(token))
	}

	client, err := authzed.NewClient(endpoint, opts...)
	if err != nil {
		resp.Diagnostics.AddError("Failed to create SpiceDB client", err.Error())
		return
	}

	resp.ResourceData = client
}

func (p *spicedbProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewRelationshipSetResource,
	}
}

func (p *spicedbProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return nil
}
