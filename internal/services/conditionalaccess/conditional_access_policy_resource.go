// Copyright IBM Corp. 2019, 2026
// SPDX-License-Identifier: MPL-2.0

package conditionalaccess

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/microsoft-graph/common-types/stable"
	"github.com/hashicorp/go-azure-sdk/microsoft-graph/identity/stable/conditionalaccesspolicy"
	"github.com/hashicorp/terraform-provider-azuread/internal/clients"
	"github.com/hashicorp/terraform-provider-azuread/internal/helpers/consistency"
	"github.com/hashicorp/terraform-provider-azuread/internal/helpers/tf"
	"github.com/hashicorp/terraform-provider-azuread/internal/helpers/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azuread/internal/helpers/tf/validation"
	"github.com/hashicorp/terraform-provider-azuread/internal/services/conditionalaccess/migrations"
)

func conditionalAccessPolicyResource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		// TODO: Once an SDKv2 documentation metadata object exists, add notes to that instead of this description
		Description: "Manages a Conditional Access Policy within Azure Active Directory.\n\n" +
			"-> **Licensing Requirements** Specifying `client_applications` property requires the activation of Microsoft Entra on your tenant and the availability of sufficient Workload Identities Premium licences (one per service principal managed by a conditional access).\n\n" +
			"-> **API Limits** This resource is subject to a restrictive API request limit of 1 request/second. Whilst Terraform will automatically back-off and retry throttled requests, if you have a large number of resource changes to make, you may wish to [reduce parallelism](https://developer.hashicorp.com/terraform/cli/commands/apply#apply-options) or specify extended [custom resource timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts).",
		CreateContext: conditionalAccessPolicyResourceCreate,
		ReadContext:   conditionalAccessPolicyResourceRead,
		UpdateContext: conditionalAccessPolicyResourceUpdate,
		DeleteContext: conditionalAccessPolicyResourceDelete,

		CustomizeDiff: conditionalAccessPolicyCustomizeDiff,

		Timeouts: &pluginsdk.ResourceTimeout{
			Create: pluginsdk.DefaultTimeout(5 * time.Minute),
			Read:   pluginsdk.DefaultTimeout(5 * time.Minute),
			Update: pluginsdk.DefaultTimeout(15 * time.Minute),
			Delete: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		Importer: pluginsdk.ImporterValidatingResourceId(func(id string) error {
			if _, errs := stable.ValidateIdentityConditionalAccessPolicyID(id, "id"); len(errs) > 0 {
				var out strings.Builder
				for _, err := range errs {
					out.WriteString(err.Error())
				}
				return errors.New(out.String())
			}
			return nil
		}),

		SchemaVersion: 1,
		StateUpgraders: []pluginsdk.StateUpgrader{
			{
				Type:    migrations.ResourceConditionalAccessPolicyInstanceResourceV0().CoreConfigSchema().ImpliedType(),
				Upgrade: migrations.ResourceConditionalAccessPolicyInstanceStateUpgradeV0,
			},
		},

		Schema: map[string]*pluginsdk.Schema{
			"display_name": {
				Description:  "The friendly name for this Conditional Access Policy.",
				Type:         pluginsdk.TypeString,
				Required:     true,
				ValidateFunc: validation.StringIsNotEmpty,
			},

			"state": {
				Description:  "The state of the policy object.",
				Type:         pluginsdk.TypeString,
				Required:     true,
				ValidateFunc: validation.StringInSlice(stable.PossibleValuesForConditionalAccessPolicyState(), false),
			},

			"conditions": {
				Description: "A `conditions` block, which specifies the rules that must be met for the policy to apply.",
				Type:        pluginsdk.TypeList,
				Required:    true,
				MaxItems:    1,
				Elem: &pluginsdk.Resource{
					Schema: map[string]*pluginsdk.Schema{
						"applications": {
							Description: "An `applications` block, which specifies applications and user actions included in and excluded from the policy.",
							Type:        pluginsdk.TypeList,
							Required:    true,
							MaxItems:    1,
							Elem: &pluginsdk.Resource{
								Schema: map[string]*pluginsdk.Schema{
									"included_applications": {
										Description:  "A list of application IDs the policy applies to, unless explicitly excluded (in `excluded_applications`). Can also be set to `All`, `None` or `Office365`.",
										Type:         pluginsdk.TypeList,
										Optional:     true,
										ExactlyOneOf: []string{"conditions.0.applications.0.included_applications", "conditions.0.applications.0.included_user_actions"},
										Elem: &pluginsdk.Schema{
											Type:         pluginsdk.TypeString,
											ValidateFunc: validation.StringIsNotEmpty,
										},
									},

									"excluded_applications": {
										Description: "A list of application IDs explicitly excluded from the policy. Can also be set to `Office365`.",
										Type:        pluginsdk.TypeList,
										Optional:    true,
										Elem: &pluginsdk.Schema{
											Type:         pluginsdk.TypeString,
											ValidateFunc: validation.StringIsNotEmpty,
										},
									},

									"included_user_actions": {
										Description:  "A list of user actions to include.",
										Type:         pluginsdk.TypeList,
										Optional:     true,
										ExactlyOneOf: []string{"conditions.0.applications.0.included_applications", "conditions.0.applications.0.included_user_actions"},
										Elem: &pluginsdk.Schema{
											Type:         pluginsdk.TypeString,
											ValidateFunc: validation.StringIsNotEmpty,
										},
									},

									"filter": schemaConditionalAccessFilter(),
								},
							},
						},

						"authentication_flow_transfer_methods": {
							Description: "A list of authentication flow transfer methods included in the policy.",
							Type:        pluginsdk.TypeSet,
							Optional:    true,
							Elem: &pluginsdk.Schema{
								Type: pluginsdk.TypeString,
								ValidateFunc: validation.StringInSlice([]string{
									string(stable.ConditionalAccessTransferMethods_AuthenticationTransfer),
									string(stable.ConditionalAccessTransferMethods_DeviceCodeFlow),
								}, false),
							},
						},

						"client_applications": {
							Description: "A `client_applications` block, which specifies Service Principals included in and excluded from the policy.",
							Type:        pluginsdk.TypeList,
							Optional:    true,
							MaxItems:    1,
							Elem: &pluginsdk.Resource{
								Schema: map[string]*pluginsdk.Schema{
									"included_service_principals": {
										Description: "A list of Service Principal IDs explicitly included in the policy. Can be set to `ServicePrincipalsInMyTenant` to include all Service Principals. This is mandatory value when at least one `excluded_service_principals` is set.",
										Type:        pluginsdk.TypeList,
										Optional:    true,
										Elem: &pluginsdk.Schema{
											Type:         pluginsdk.TypeString,
											ValidateFunc: validation.StringIsNotEmpty,
										},
									},

									"excluded_service_principals": {
										Description: "A list of Service Principal IDs explicitly excluded in the policy.",
										Type:        pluginsdk.TypeList,
										Optional:    true,
										Elem: &pluginsdk.Schema{
											Type:         pluginsdk.TypeString,
											ValidateFunc: validation.StringIsNotEmpty,
										},
									},

									"filter": schemaConditionalAccessFilter(),
								},
							},
						},

						"users": {
							Description: "A `users` block, which specifies users, groups, and roles included in and excluded from the policy.",
							Type:        pluginsdk.TypeList,
							Required:    true,
							MaxItems:    1,
							Elem: &pluginsdk.Resource{
								Schema: map[string]*pluginsdk.Schema{
									"included_users": {
										Description:  "A list of user IDs in scope of policy unless explicitly excluded, or `None` or `All` or `GuestsOrExternalUsers`.",
										Type:         pluginsdk.TypeList,
										Optional:     true,
										AtLeastOneOf: []string{"conditions.0.users.0.included_groups", "conditions.0.users.0.included_roles", "conditions.0.users.0.included_users", "conditions.0.users.0.included_guests_or_external_users"},
										Elem: &pluginsdk.Schema{
											Type:         pluginsdk.TypeString,
											ValidateFunc: validation.StringIsNotEmpty,
										},
									},

									"excluded_users": {
										Description: "A list of user IDs excluded from scope of policy and/or `GuestsOrExternalUsers`.",
										Type:        pluginsdk.TypeList,
										Optional:    true,
										Elem: &pluginsdk.Schema{
											Type:         pluginsdk.TypeString,
											ValidateFunc: validation.StringIsNotEmpty,
										},
									},

									"included_groups": {
										Description:  "A list of group IDs in scope of policy unless explicitly excluded.",
										Type:         pluginsdk.TypeList,
										Optional:     true,
										AtLeastOneOf: []string{"conditions.0.users.0.included_groups", "conditions.0.users.0.included_roles", "conditions.0.users.0.included_users", "conditions.0.users.0.included_guests_or_external_users"},
										Elem: &pluginsdk.Schema{
											Type:         pluginsdk.TypeString,
											ValidateFunc: validation.StringIsNotEmpty,
										},
									},

									"excluded_groups": {
										Description: "A list of group IDs excluded from scope of policy.",
										Type:        pluginsdk.TypeList,
										Optional:    true,
										Elem: &pluginsdk.Schema{
											Type:         pluginsdk.TypeString,
											ValidateFunc: validation.StringIsNotEmpty,
										},
									},

									"included_roles": {
										Description:  "A list of role template IDs in scope of policy unless explicitly excluded.",
										Type:         pluginsdk.TypeList,
										Optional:     true,
										AtLeastOneOf: []string{"conditions.0.users.0.included_groups", "conditions.0.users.0.included_roles", "conditions.0.users.0.included_users", "conditions.0.users.0.included_guests_or_external_users"},
										Elem: &pluginsdk.Schema{
											Type:         pluginsdk.TypeString,
											ValidateFunc: validation.StringIsNotEmpty,
										},
									},

									"excluded_roles": {
										Description: "A list of role template IDs excluded from scope of policy.",
										Type:        pluginsdk.TypeList,
										Optional:    true,
										Elem: &pluginsdk.Schema{
											Type:         pluginsdk.TypeString,
											ValidateFunc: validation.StringIsNotEmpty,
										},
									},

									"included_guests_or_external_users": {
										Description:  "An `included_guests_or_external_users` block, which specifies internal guests and external users in scope of the policy.",
										Type:         pluginsdk.TypeList,
										Optional:     true,
										AtLeastOneOf: []string{"conditions.0.users.0.included_groups", "conditions.0.users.0.included_roles", "conditions.0.users.0.included_users", "conditions.0.users.0.included_guests_or_external_users"},
										Elem: &pluginsdk.Resource{
											Schema: map[string]*pluginsdk.Schema{
												"guest_or_external_user_types": {
													Description: "A list of guest or external user types.",
													Type:        pluginsdk.TypeList,
													Required:    true,
													Elem: &pluginsdk.Schema{
														Type:         pluginsdk.TypeString,
														ValidateFunc: validation.StringInSlice(stable.PossibleValuesForConditionalAccessGuestOrExternalUserTypes(), false),
													},
												},

												"external_tenants": {
													Description: "An `external_tenants` block, which specifies external tenants in the policy scope.",
													Type:        pluginsdk.TypeList,
													Optional:    true,
													Elem: &pluginsdk.Resource{
														Schema: map[string]*pluginsdk.Schema{
															"membership_kind": {
																Description:  "The external tenant membership kind.",
																Type:         pluginsdk.TypeString,
																Required:     true,
																ValidateFunc: validation.StringInSlice(stable.PossibleValuesForConditionalAccessExternalTenantsMembershipKind(), false),
															},

															"members": {
																Description: "A list tenant IDs. Can only be specified if `membership_kind` is `enumerated`.",
																Type:        pluginsdk.TypeList,
																Optional:    true,
																Elem: &pluginsdk.Schema{
																	Type:         pluginsdk.TypeString,
																	ValidateFunc: validation.StringIsNotEmpty,
																},
															},
														},
													},
												},
											},
										},
									},

									"excluded_guests_or_external_users": {
										Description: "An `excluded_guests_or_external_users` block, which specifies internal guests and external users excluded from the scope of the policy.",
										Type:        pluginsdk.TypeList,
										Optional:    true,
										Elem: &pluginsdk.Resource{
											Schema: map[string]*pluginsdk.Schema{
												"guest_or_external_user_types": {
													Description: "A list of guest or external user types.",
													Type:        pluginsdk.TypeList,
													Required:    true,
													Elem: &pluginsdk.Schema{
														Type:         pluginsdk.TypeString,
														ValidateFunc: validation.StringInSlice(stable.PossibleValuesForConditionalAccessGuestOrExternalUserTypes(), false),
													},
												},

												"external_tenants": {
													Description: "An `external_tenants` block, which specifies external tenants in the policy scope.",
													Type:        pluginsdk.TypeList,
													Optional:    true,
													Elem: &pluginsdk.Resource{
														Schema: map[string]*pluginsdk.Schema{
															"membership_kind": {
																Description:  "The external tenant membership kind.",
																Type:         pluginsdk.TypeString,
																Required:     true,
																ValidateFunc: validation.StringInSlice(stable.PossibleValuesForConditionalAccessExternalTenantsMembershipKind(), false),
															},

															"members": {
																Description: "A list tenant IDs. Can only be specified if `membership_kind` is `enumerated`.",
																Type:        pluginsdk.TypeList,
																Optional:    true,
																Elem: &pluginsdk.Schema{
																	Type:         pluginsdk.TypeString,
																	ValidateFunc: validation.StringIsNotEmpty,
																},
															},
														},
													},
												},
											},
										},
									},
								},
							},
						},

						"client_app_types": {
							Description: "A list of client application types included in the policy.",
							Type:        pluginsdk.TypeList,
							Required:    true,
							Elem: &pluginsdk.Schema{
								Type:         pluginsdk.TypeString,
								ValidateFunc: validation.StringInSlice(stable.PossibleValuesForConditionalAccessClientApp(), false),
							},
						},

						"devices": {
							Description: "A `devices` block can be added to an existing policy, but removing the `devices` block forces a new resource to be created.",
							Type:        pluginsdk.TypeList,
							Optional:    true,
							MaxItems:    1,
							Elem: &pluginsdk.Resource{
								Schema: map[string]*pluginsdk.Schema{
									"filter": schemaConditionalAccessFilter(),
								},
							},
						},

						// The Microsoft Entra admin center renamed this condition from "Location" to "Network", however this is
						// a portal label change only and the underlying Microsoft Graph API is unchanged (still `locations`).
						// See https://learn.microsoft.com/entra/identity/conditional-access/concept-assignment-network
						// TODO: consider renaming this block to `network` in v4.0 to align with the portal terminology.
						"locations": {
							Description: "A `locations` block, which specifies locations included in and excluded from the policy. In the Microsoft Entra admin center this condition was renamed from **Location** to **Network**; this is a portal label change only and the underlying API is unchanged. See [Conditional Access Policy: Using Network Signals](https://learn.microsoft.com/entra/identity/conditional-access/concept-assignment-network) for more information.",
							Type:        pluginsdk.TypeList,
							Optional:    true,
							MaxItems:    1,
							Elem: &pluginsdk.Resource{
								Schema: map[string]*pluginsdk.Schema{
									"included_locations": {
										Description: "A list of location IDs in scope of policy unless explicitly excluded. Can also be set to `All`, or `AllTrusted`.",
										Type:        pluginsdk.TypeList,
										Required:    true,
										Elem: &pluginsdk.Schema{
											Type:         pluginsdk.TypeString,
											ValidateFunc: validation.StringIsNotEmpty,
										},
									},

									"excluded_locations": {
										Description: "A list of location IDs excluded from scope of policy. Can also be set to `AllTrusted`.",
										Type:        pluginsdk.TypeList,
										Optional:    true,
										Elem: &pluginsdk.Schema{
											Type:         pluginsdk.TypeString,
											ValidateFunc: validation.StringIsNotEmpty,
										},
									},
								},
							},
						},

						"platforms": {
							Description: "A `platforms` block, which specifies platforms included in and excluded from the policy.",
							Type:        pluginsdk.TypeList,
							Optional:    true,
							MaxItems:    1,
							Elem: &pluginsdk.Resource{
								Schema: map[string]*pluginsdk.Schema{
									"included_platforms": {
										Description: "A list of platforms the policy applies to, unless explicitly excluded.",
										Type:        pluginsdk.TypeList,
										Required:    true,
										Elem: &pluginsdk.Schema{
											Type:         pluginsdk.TypeString,
											ValidateFunc: validation.StringInSlice(stable.PossibleValuesForConditionalAccessDevicePlatform(), false),
										},
									},

									"excluded_platforms": {
										Description: "A list of platforms explicitly excluded from the policy.",
										Type:        pluginsdk.TypeList,
										Optional:    true,
										Elem: &pluginsdk.Schema{
											Type:         pluginsdk.TypeString,
											ValidateFunc: validation.StringInSlice(stable.PossibleValuesForConditionalAccessDevicePlatform(), false),
										},
									},
								},
							},
						},

						"service_principal_risk_levels": {
							Description: "A list of Service Principal sign-in risk levels included in the policy.",
							Type:        pluginsdk.TypeList,
							Optional:    true,
							Elem: &pluginsdk.Schema{
								Type:         pluginsdk.TypeString,
								ValidateFunc: validation.StringInSlice(stable.PossibleValuesForRiskLevel(), false),
							},
						},

						"sign_in_risk_levels": {
							Description: "A list of user sign-in risk levels included in the policy.",
							Type:        pluginsdk.TypeList,
							Optional:    true,
							Elem: &pluginsdk.Schema{
								Type:         pluginsdk.TypeString,
								ValidateFunc: validation.StringInSlice(stable.PossibleValuesForRiskLevel(), false),
							},
						},

						"user_risk_levels": {
							Description: "A list of user risk levels included in the policy.",
							Type:        pluginsdk.TypeList,
							Optional:    true,
							Elem: &pluginsdk.Schema{
								Type:         pluginsdk.TypeString,
								ValidateFunc: validation.StringInSlice(stable.PossibleValuesForRiskLevel(), false),
							},
						},

						"insider_risk_levels": {
							Description:  "The insider risk level in the policy.",
							Type:         pluginsdk.TypeString,
							Optional:     true,
							Computed:     true,
							ValidateFunc: validation.StringInSlice(stable.PossibleValuesForConditionalAccessInsiderRiskLevels(), false),
						},
					},
				},
			},

			"grant_controls": {
				Description:  "A `grant_controls` block, which specifies the grant controls that must be fulfilled to pass the policy.",
				Type:         pluginsdk.TypeList,
				Optional:     true,
				MaxItems:     1,
				AtLeastOneOf: []string{"grant_controls", "session_controls"},
				Elem: &pluginsdk.Resource{
					Schema: map[string]*pluginsdk.Schema{
						"operator": {
							Description:  "The relationship of the grant controls.",
							Type:         pluginsdk.TypeString,
							Required:     true,
							ValidateFunc: validation.StringInSlice([]string{"AND", "OR"}, false),
						},

						"built_in_controls": {
							Description:  "List of built-in controls required by the policy.",
							Type:         pluginsdk.TypeList,
							Optional:     true,
							AtLeastOneOf: []string{"grant_controls.0.built_in_controls", "grant_controls.0.authentication_strength_policy_id", "grant_controls.0.terms_of_use"},
							Elem: &pluginsdk.Schema{
								Type:         pluginsdk.TypeString,
								ValidateFunc: validation.StringInSlice(stable.PossibleValuesForConditionalAccessGrantControl(), false),
							},
						},

						"authentication_strength_policy_id": {
							Description:  "ID of an Authentication Strength Policy to use in this policy. When using a hard-coded ID, the UUID value should be prefixed with: `/policies/authenticationStrengthPolicies/`.",
							Type:         pluginsdk.TypeString,
							Optional:     true,
							ValidateFunc: stable.ValidatePolicyAuthenticationStrengthPolicyID,
							AtLeastOneOf: []string{"grant_controls.0.built_in_controls", "grant_controls.0.authentication_strength_policy_id", "grant_controls.0.terms_of_use"},
						},

						"custom_authentication_factors": {
							Description: "List of custom controls IDs required by the policy.",
							Type:        pluginsdk.TypeList,
							Optional:    true,
							Elem: &pluginsdk.Schema{
								Type:         pluginsdk.TypeString,
								ValidateFunc: validation.StringIsNotEmpty,
							},
						},

						"terms_of_use": {
							Description:  "List of terms of use IDs required by the policy.",
							Type:         pluginsdk.TypeList,
							Optional:     true,
							AtLeastOneOf: []string{"grant_controls.0.built_in_controls", "grant_controls.0.authentication_strength_policy_id", "grant_controls.0.terms_of_use"},
							Elem: &pluginsdk.Schema{
								Type:         pluginsdk.TypeString,
								ValidateFunc: validation.StringIsNotEmpty,
							},
						},
					},
				},
			},

			"session_controls": {
				Description:      "A `session_controls` block, which specifies the session controls that are enforced after sign-in.",
				Type:             pluginsdk.TypeList,
				Optional:         true,
				MaxItems:         1,
				DiffSuppressFunc: conditionalAccessPolicyDiffSuppress,
				AtLeastOneOf:     []string{"grant_controls", "session_controls"},
				Elem: &pluginsdk.Resource{
					Schema: map[string]*pluginsdk.Schema{
						"application_enforced_restrictions_enabled": {
							Description: "Whether application enforced restrictions are enabled.",
							Type:        pluginsdk.TypeBool,
							Optional:    true,
						},

						"cloud_app_security_policy": {
							Description:  "Enables cloud app security and specifies the cloud app security policy to use.",
							Type:         pluginsdk.TypeString,
							Optional:     true,
							ValidateFunc: validation.StringInSlice(stable.PossibleValuesForCloudAppSecuritySessionControlType(), false),
						},

						"disable_resilience_defaults": {
							Description: "Disables [resilience defaults](https://learn.microsoft.com/azure/active-directory/conditional-access/resilience-defaults).",
							Type:        pluginsdk.TypeBool,
							Optional:    true,
						},

						"persistent_browser_mode": {
							Description:  "Session control to define whether to persist cookies.",
							Type:         pluginsdk.TypeString,
							Optional:     true,
							ValidateFunc: validation.StringInSlice(stable.PossibleValuesForPersistentBrowserSessionMode(), false),
						},

						"sign_in_frequency": {
							Description:  "Number of days or hours to enforce sign-in frequency.",
							Type:         pluginsdk.TypeInt,
							Optional:     true,
							ValidateFunc: validation.IntAtLeast(0),
							RequiredWith: []string{"session_controls.0.sign_in_frequency_period"},
						},

						"sign_in_frequency_authentication_type": {
							Description:  "Authentication type for enforcing sign-in frequency.",
							Type:         pluginsdk.TypeString,
							Optional:     true,
							Computed:     true,
							ValidateFunc: validation.StringInSlice(stable.PossibleValuesForSignInFrequencyAuthenticationType(), false),
						},

						"sign_in_frequency_interval": {
							Description:  "The interval to apply to sign-in frequency control.",
							Type:         pluginsdk.TypeString,
							Optional:     true,
							Computed:     true,
							ValidateFunc: validation.StringInSlice(stable.PossibleValuesForSignInFrequencyInterval(), false),
						},

						"sign_in_frequency_period": {
							Description:  "The time period to enforce sign-in frequency.",
							Type:         pluginsdk.TypeString,
							Optional:     true,
							ValidateFunc: validation.StringInSlice(stable.PossibleValuesForSigninFrequencyType(), false),
							RequiredWith: []string{"session_controls.0.sign_in_frequency"},
						},
					},
				},
			},

			"object_id": {
				Description: "The object ID of the policy.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
			},
		},
	}
}

func conditionalAccessPolicyCustomizeDiff(_ context.Context, diff *pluginsdk.ResourceDiff, _ interface{}) error {
	// The API does not like sessionControls being set with ineffectual properties, so this additional validation complements
	// AtLeastOneOf: []string{"grant_controls", "session_controls"} by helping to ensure that either `grant_controls` or a
	// _useful_ `session_controls` block has been set in the configuration.
	var sessionControlsSetButIneffective bool
	if diff.Get("session_controls.#").(int) == 1 && !diff.Get("session_controls.0.application_enforced_restrictions_enabled").(bool) &&
		diff.Get("session_controls.0.cloud_app_security_policy").(string) == "" && !diff.Get("session_controls.0.disable_resilience_defaults").(bool) &&
		diff.Get("session_controls.0.persistent_browser_mode").(string) == "" && diff.Get("session_controls.0.sign_in_frequency").(int) == 0 &&
		diff.Get("session_controls.0.sign_in_frequency_authentication_type").(string) == string(stable.SignInFrequencyAuthenticationType_PrimaryAndSecondaryAuthentication) &&
		diff.Get("session_controls.0.sign_in_frequency_interval").(string) == string(stable.SignInFrequencyInterval_TimeBased) {
		sessionControlsSetButIneffective = true
	}
	if diff.Get("grant_controls.#").(int) == 0 && sessionControlsSetButIneffective {
		return fmt.Errorf("when specifying `session_controls` but not `grant_controls`, one of the properties in the `session_controls` block must be set to an effective value in order for session controls to work")
	}

	if diff.Get("session_controls.#").(int) == 1 {
		if diff.Get("session_controls.0.sign_in_frequency_interval").(string) == string(stable.SignInFrequencyInterval_EveryTime) {
			if diff.Get("session_controls.0.sign_in_frequency").(int) != 0 || diff.Get("session_controls.0.sign_in_frequency_period").(string) != "" {
				return fmt.Errorf("when `session_controls.sign_in_frequency_interval` is set to `%s`, `sign_in_frequency` and `sign_in_frequency_period` are not valid", stable.SignInFrequencyInterval_EveryTime)
			}
		}
	}

	return nil
}

func conditionalAccessPolicyDiffSuppress(k, old, new string, d *pluginsdk.ResourceData) bool {
	suppress := false

	// When ineffectual `session_controls` are specified, you must send `sessionControls: null`, and when policy has ineffectual
	// `sessionControls`, the API condenses it to `sessionControls: null` in the response.
	if k == "session_controls.#" && old == "0" && new == "1" {
		sessionControlsRaw := d.Get("session_controls").([]interface{})
		if len(sessionControlsRaw) == 1 && sessionControlsRaw[0] != nil {
			sessionControls := sessionControlsRaw[0].(map[string]interface{})

			// Suppress by default, but only if all the block properties have a non-default value
			suppress = true
			if v, ok := sessionControls["application_enforced_restrictions_enabled"]; ok && v.(bool) {
				suppress = false
			}
			if v, ok := sessionControls["cloud_app_security_policy"]; ok && v.(string) != "" {
				suppress = false
			}
			if v, ok := sessionControls["disable_resilience_defaults"]; ok && v.(bool) {
				suppress = false
			}
			if v, ok := sessionControls["persistent_browser_mode"]; ok && v.(string) != "" {
				suppress = false
			}
			if v, ok := sessionControls["sign_in_frequency"]; ok && v.(int) > 0 {
				suppress = false
			}
			if v, ok := sessionControls["sign_in_frequency_authentication_type"]; ok && v.(string) != "" {
				suppress = false
			}
			if v, ok := sessionControls["sign_in_frequency_interval"]; ok && v.(string) != "" {
				suppress = false
			}
			if v, ok := sessionControls["sign_in_frequency_period"]; ok && v.(string) != "" {
				suppress = false
			}
		}
	}

	return suppress
}

func conditionalAccessPolicyResourceCreate(ctx context.Context, d *pluginsdk.ResourceData, meta interface{}) pluginsdk.Diagnostics {
	client := meta.(*clients.Client).ConditionalAccess.PolicyClient

	var err error

	var grantControls *stable.ConditionalAccessGrantControls
	if v, ok := d.GetOk("grant_controls"); ok {
		grantControls, err = expandConditionalAccessGrantControls(v.([]interface{}))
		if err != nil {
			return tf.ErrorDiagPathF(err, "grant_controls", "Parsing `grant_controls`")
		}
	}

	var sessionControls *stable.ConditionalAccessSessionControls
	if v, ok := d.GetOk("session_controls"); ok {
		sessionControls = expandConditionalAccessSessionControls(v.([]interface{}))
	}

	properties := stable.ConditionalAccessPolicy{
		DisplayName:     pointer.To(d.Get("display_name").(string)),
		State:           pointer.ToEnum[stable.ConditionalAccessPolicyState](d.Get("state").(string)),
		Conditions:      expandConditionalAccessConditionSet(d.Get("conditions").([]interface{})),
		GrantControls:   grantControls,
		SessionControls: sessionControls,
	}

	resp, err := client.CreateConditionalAccessPolicy(ctx, properties, conditionalaccesspolicy.DefaultCreateConditionalAccessPolicyOperationOptions())
	if err != nil {
		return tf.ErrorDiagF(err, "Could not create conditional access policy")
	}

	policy := resp.Model
	if policy == nil {
		return tf.ErrorDiagF(errors.New("model was nil"), "Could not create conditional access policy")
	}

	if policy.Id == nil || *policy.Id == "" {
		return tf.ErrorDiagF(errors.New("bad API response"), "Object ID returned for conditional access policy is nil/empty")
	}

	id := stable.NewIdentityConditionalAccessPolicyID(pointer.From(policy.Id))

	// Consistency check
	if err = consistency.WaitForUpdate(ctx, func(ctx context.Context) (*bool, error) {
		resp, err := client.GetConditionalAccessPolicy(ctx, id, conditionalaccesspolicy.DefaultGetConditionalAccessPolicyOperationOptions())
		if err != nil {
			if response.WasNotFound(resp.HttpResponse) {
				return pointer.To(false), nil
			}
			return pointer.To(false), err
		}
		return pointer.To(resp.Model != nil), nil
	}); err != nil {
		return tf.ErrorDiagF(err, "Waiting for creation of %s", id)
	}

	d.SetId(id.ID())

	return conditionalAccessPolicyResourceRead(ctx, d, meta)
}

func conditionalAccessPolicyResourceUpdate(ctx context.Context, d *pluginsdk.ResourceData, meta interface{}) pluginsdk.Diagnostics {
	client := meta.(*clients.Client).ConditionalAccess.PolicyClient

	id, err := stable.ParseIdentityConditionalAccessPolicyID(d.Id())
	if err != nil {
		return tf.ErrorDiagPathF(err, "id", "Parsing Conditional Access Policy ID")
	}

	var grantControls *stable.ConditionalAccessGrantControls
	if v, ok := d.GetOk("grant_controls"); ok {
		grantControls, err = expandConditionalAccessGrantControls(v.([]interface{}))
		if err != nil {
			return tf.ErrorDiagPathF(err, "grant_controls", "Parsing `grant_controls`")
		}
	}

	var sessionControls *stable.ConditionalAccessSessionControls
	if v, ok := d.GetOk("session_controls"); ok {
		sessionControls = expandConditionalAccessSessionControls(v.([]interface{}))
	}

	properties := stable.ConditionalAccessPolicy{
		DisplayName:     pointer.To(d.Get("display_name").(string)),
		State:           pointer.ToEnum[stable.ConditionalAccessPolicyState](d.Get("state").(string)),
		Conditions:      expandConditionalAccessConditionSet(d.Get("conditions").([]interface{})),
		GrantControls:   grantControls,
		SessionControls: sessionControls,
	}

	if _, err := client.UpdateConditionalAccessPolicy(ctx, *id, properties, conditionalaccesspolicy.DefaultUpdateConditionalAccessPolicyOperationOptions()); err != nil {
		return tf.ErrorDiagF(err, "Could not update conditional access policy with ID: %q", d.Id())
	}

	// Poll for 5 retrievals of the updated policy. We don't check every property as this is prone to getting stuck
	// in a timeout loop, instead we're hoping that this allows enough time/activity for the update to be reflected.
	log.Printf("[DEBUG] Waiting for conditional access policy %q to be updated", d.Id())
	timeout, _ := ctx.Deadline()
	stateConf := &pluginsdk.StateChangeConf{
		Pending:                   []string{"Pending"},
		Target:                    []string{"Done"},
		Timeout:                   time.Until(timeout),
		MinTimeout:                5 * time.Second,
		ContinuousTargetOccurence: 5,
		Refresh: func() (interface{}, string, error) {
			resp, err := client.GetConditionalAccessPolicy(ctx, *id, conditionalaccesspolicy.DefaultGetConditionalAccessPolicyOperationOptions())
			if err != nil {
				return nil, "Error", err
			}

			policy := resp.Model
			if policy == nil {
				return "stub", "Pending", nil
			}
			if policy.DisplayName == nil || *policy.DisplayName != d.Get("display_name").(string) {
				return "stub", "Pending", nil
			}
			if policy.State == nil || *policy.State != stable.ConditionalAccessPolicyState(d.Get("state").(string)) {
				return "stub", "Pending", nil
			}

			return "stub", "Done", nil
		},
	}
	if _, err := stateConf.WaitForStateContext(ctx); err != nil {
		return tf.ErrorDiagF(err, "waiting for update of conditional access policy with ID %q", d.Id())
	}

	return nil
}

func conditionalAccessPolicyResourceRead(ctx context.Context, d *pluginsdk.ResourceData, meta interface{}) pluginsdk.Diagnostics {
	client := meta.(*clients.Client).ConditionalAccess.PolicyClient

	id, err := stable.ParseIdentityConditionalAccessPolicyID(d.Id())
	if err != nil {
		return tf.ErrorDiagPathF(err, "id", "Parsing Conditional Access Policy ID")
	}

	resp, err := client.GetConditionalAccessPolicy(ctx, *id, conditionalaccesspolicy.DefaultGetConditionalAccessPolicyOperationOptions())
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			log.Printf("[DEBUG] %s not found - removing from state", id)
			d.SetId("")
			return nil
		}

		return tf.ErrorDiagPathF(err, "id", "retrieving %s", id)
	}

	policy := resp.Model
	if policy == nil {
		return tf.ErrorDiagF(errors.New("model was nil"), "retrieving %s", id)
	}

	tf.Set(d, "object_id", pointer.From(policy.Id))
	tf.Set(d, "display_name", pointer.From(policy.DisplayName))
	tf.Set(d, "state", pointer.From(policy.State))
	tf.Set(d, "conditions", flattenConditionalAccessConditionSet(policy.Conditions))
	tf.Set(d, "grant_controls", flattenConditionalAccessGrantControls(policy.GrantControls))
	tf.Set(d, "session_controls", flattenConditionalAccessSessionControls(policy.SessionControls))

	return nil
}

func conditionalAccessPolicyResourceDelete(ctx context.Context, d *pluginsdk.ResourceData, meta interface{}) pluginsdk.Diagnostics {
	client := meta.(*clients.Client).ConditionalAccess.PolicyClient

	id, err := stable.ParseIdentityConditionalAccessPolicyID(d.Id())
	if err != nil {
		return tf.ErrorDiagPathF(err, "id", "Parsing Conditional Access Policy ID")
	}

	resp, err := client.GetConditionalAccessPolicy(ctx, *id, conditionalaccesspolicy.DefaultGetConditionalAccessPolicyOperationOptions())
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			log.Printf("[DEBUG] %s already deleted", id)
			return nil
		}

		return tf.ErrorDiagPathF(err, "id", "retrieving %s", id)
	}

	if _, err = client.DeleteConditionalAccessPolicy(ctx, *id, conditionalaccesspolicy.DefaultDeleteConditionalAccessPolicyOperationOptions()); err != nil {
		return tf.ErrorDiagPathF(err, "id", "Deleting %s", id)
	}

	if err := consistency.WaitForDeletion(ctx, func(ctx context.Context) (*bool, error) {
		if resp, err := client.GetConditionalAccessPolicy(ctx, *id, conditionalaccesspolicy.DefaultGetConditionalAccessPolicyOperationOptions()); err != nil {
			if response.WasNotFound(resp.HttpResponse) {
				return pointer.To(false), nil
			}
			return nil, err
		}
		return pointer.To(true), nil
	}); err != nil {
		return tf.ErrorDiagF(err, "Waiting for deletion of %s", id)
	}

	return nil
}
