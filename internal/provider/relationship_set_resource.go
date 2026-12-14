package provider

import (
	"context"
	"fmt"
	"io"
	"regexp"
	"strings"

	v1 "github.com/authzed/authzed-go/proto/authzed/api/v1"
	authzed "github.com/authzed/authzed-go/v1"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var subjectPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*[a-z0-9]:[a-zA-Z0-9/_|\-=+]+$`)

type relationshipSetResource struct {
	client *authzed.Client
}

type relationshipSetModel struct {
	ID           types.String `tfsdk:"id"`
	ResourceType types.String `tfsdk:"resource_type"`
	ResourceID   types.String `tfsdk:"resource_id"`
	Relation     types.String `tfsdk:"relation"`
	Subjects     types.Set    `tfsdk:"subjects"`
}

func NewRelationshipSetResource() resource.Resource {
	return &relationshipSetResource{}
}

func (r *relationshipSetResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_relationship_set"
}

func (r *relationshipSetResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Authoritatively manages the full set of subjects for a single " +
			"(resource, relation) pair in SpiceDB. Subjects added outside Terraform are " +
			"deleted on the next apply; subjects missing from SpiceDB are re-added.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "Synthetic ID: resource_type/resource_id/relation.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"resource_type": schema.StringAttribute{
				Required:    true,
				Description: "SpiceDB resource type (e.g. system).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"resource_id": schema.StringAttribute{
				Required:    true,
				Description: "SpiceDB resource ID (e.g. global).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"relation": schema.StringAttribute{
				Required:    true,
				Description: "Relation on the resource (e.g. superuser_engineering).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"subjects": schema.SetAttribute{
				Required:    true,
				ElementType: types.StringType,
				Description: "Complete set of subjects as type:id strings (e.g. user:jose). " +
					"This is the authoritative list: anything else on this relation is removed.",
				Validators: []validator.Set{subjectsValidator{}},
			},
		},
	}
}

func (r *relationshipSetResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	client, ok := req.ProviderData.(*authzed.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected provider data",
			fmt.Sprintf("expected *authzed.Client, got %T", req.ProviderData),
		)
		return
	}
	r.client = client
}

func (r *relationshipSetResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan relationshipSetModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.reconcile(ctx, &plan); err != nil {
		resp.Diagnostics.AddError("Failed to write relationships", err.Error())
		return
	}

	plan.ID = types.StringValue(modelID(&plan))
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *relationshipSetResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state relationshipSetModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	actual, err := r.readSubjects(ctx, &state)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read relationships", err.Error())
		return
	}

	subjects, diags := types.SetValueFrom(ctx, types.StringType, actual)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	state.Subjects = subjects
	state.ID = types.StringValue(modelID(&state))
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *relationshipSetResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan relationshipSetModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.reconcile(ctx, &plan); err != nil {
		resp.Diagnostics.AddError("Failed to write relationships", err.Error())
		return
	}

	plan.ID = types.StringValue(modelID(&plan))
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *relationshipSetResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state relationshipSetModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.DeleteRelationships(ctx, &v1.DeleteRelationshipsRequest{
		RelationshipFilter: &v1.RelationshipFilter{
			ResourceType:       state.ResourceType.ValueString(),
			OptionalResourceId: state.ResourceID.ValueString(),
			OptionalRelation:   state.Relation.ValueString(),
		},
	})
	if err != nil {
		resp.Diagnostics.AddError("Failed to delete relationships", err.Error())
	}
}

func (r *relationshipSetResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "/")
	if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
		resp.Diagnostics.AddError(
			"Invalid import ID",
			fmt.Sprintf("expected resource_type/resource_id/relation, got %q", req.ID),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("resource_type"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("resource_id"), parts[1])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("relation"), parts[2])...)
}

// reconcile makes SpiceDB match the planned subject set exactly, in a single
// atomic WriteRelationships call: TOUCH every desired subject, DELETE every
// subject present in SpiceDB but not in the plan.
func (r *relationshipSetResource) reconcile(ctx context.Context, plan *relationshipSetModel) error {
	var desired []string
	if diags := plan.Subjects.ElementsAs(ctx, &desired, false); diags.HasError() {
		return fmt.Errorf("reading planned subjects: %v", diags.Errors())
	}

	actual, err := r.readSubjects(ctx, plan)
	if err != nil {
		return err
	}

	desiredSet := make(map[string]struct{}, len(desired))
	for _, s := range desired {
		desiredSet[s] = struct{}{}
	}

	var updates []*v1.RelationshipUpdate
	for _, s := range desired {
		updates = append(updates, &v1.RelationshipUpdate{
			Operation:    v1.RelationshipUpdate_OPERATION_TOUCH,
			Relationship: r.relationship(plan, s),
		})
	}
	for _, s := range actual {
		if _, ok := desiredSet[s]; !ok {
			updates = append(updates, &v1.RelationshipUpdate{
				Operation:    v1.RelationshipUpdate_OPERATION_DELETE,
				Relationship: r.relationship(plan, s),
			})
		}
	}

	if len(updates) == 0 {
		return nil
	}

	_, err = r.client.WriteRelationships(ctx, &v1.WriteRelationshipsRequest{Updates: updates})
	return err
}

// readSubjects returns every subject currently on the (resource, relation)
// pair, as type:id strings, using full consistency so drift detection never
// acts on a stale view.
func (r *relationshipSetResource) readSubjects(ctx context.Context, m *relationshipSetModel) ([]string, error) {
	stream, err := r.client.ReadRelationships(ctx, &v1.ReadRelationshipsRequest{
		Consistency: &v1.Consistency{
			Requirement: &v1.Consistency_FullyConsistent{FullyConsistent: true},
		},
		RelationshipFilter: &v1.RelationshipFilter{
			ResourceType:       m.ResourceType.ValueString(),
			OptionalResourceId: m.ResourceID.ValueString(),
			OptionalRelation:   m.Relation.ValueString(),
		},
	})
	if err != nil {
		return nil, err
	}

	// Never nil: types.SetValueFrom turns a nil slice into a null set, which
	// perpetually diffs against an empty subjects list in config.
	subjects := []string{}
	for {
		result, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		sub := result.Relationship.Subject
		s := sub.Object.ObjectType + ":" + sub.Object.ObjectId
		if sub.OptionalRelation != "" {
			s += "#" + sub.OptionalRelation
		}
		subjects = append(subjects, s)
	}
	return subjects, nil
}

func (r *relationshipSetResource) relationship(m *relationshipSetModel, subject string) *v1.Relationship {
	subjectType, subjectID, _ := strings.Cut(subject, ":")
	return &v1.Relationship{
		Resource: &v1.ObjectReference{
			ObjectType: m.ResourceType.ValueString(),
			ObjectId:   m.ResourceID.ValueString(),
		},
		Relation: m.Relation.ValueString(),
		Subject: &v1.SubjectReference{
			Object: &v1.ObjectReference{
				ObjectType: subjectType,
				ObjectId:   subjectID,
			},
		},
	}
}

func modelID(m *relationshipSetModel) string {
	return m.ResourceType.ValueString() + "/" + m.ResourceID.ValueString() + "/" + m.Relation.ValueString()
}

// subjectsValidator rejects subject strings that are not plain type:id.
type subjectsValidator struct{}

func (subjectsValidator) Description(_ context.Context) string {
	return "subjects must be type:id strings, e.g. user:jose"
}

func (v subjectsValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (subjectsValidator) ValidateSet(ctx context.Context, req validator.SetRequest, resp *validator.SetResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	var subjects []types.String
	if diags := req.ConfigValue.ElementsAs(ctx, &subjects, false); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}
	for _, s := range subjects {
		if s.IsNull() || s.IsUnknown() {
			continue
		}
		if !subjectPattern.MatchString(s.ValueString()) {
			resp.Diagnostics.AddAttributeError(
				req.Path,
				"Invalid subject",
				fmt.Sprintf("%q is not a valid type:id subject (e.g. user:jose)", s.ValueString()),
			)
		}
	}
}
