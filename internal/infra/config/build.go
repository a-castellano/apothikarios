package config

import (
	"fmt"
	"slices"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// object is a map of the configuration file, as decodeDocument returns it.
type object = map[string]any

// buildConfiguration turns a document that passed the schema into the
// Configuration of the domain, with the defaults of decision 0002 for the
// optional fields: report_unmanaged_keys and verify_signatures true,
// merge_rule source_order, snapshots latest, retries 0, every other boolean
// false. Resources, keys and endpoints come sorted by name, as the domain
// expects. It trusts the schema: a value of an unexpected type is read as
// its zero value.
//
// This function was written by an AI agent (Claude).
func buildConfiguration(document object) domain.Configuration {
	return domain.Configuration{
		API:               buildAPI(objectAt(document, "api")),
		StateFile:         stringAt(document, "state_file"),
		ExecutionSchedule: scheduleAt(document, "execution_schedule"),
		Resources: domain.Resources{
			LocalRepos:   buildEach(objectAt(document, "local_repos"), buildLocalRepo),
			Mirrors:      buildEach(objectAt(document, "mirrors"), buildMirror),
			Merges:       buildEach(objectAt(document, "merges"), buildMerge),
			Publications: buildEach(objectAt(document, "publications"), buildPublication),
		},
		GPG:      buildGPG(objectAt(document, "gpg")),
		Webhooks: buildWebhooks(objectAt(document, "webhooks")),
	}
}

// sortedKeys returns the keys of a map sorted by name.
//
// This function was written by an AI agent (Claude).
func sortedKeys[V any](values map[string]V) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}

// buildEach builds one item from each entry of a map keyed by names, sorted
// by name.
//
// This function was written by an AI agent (Claude).
func buildEach[T any](entries object, build func(name string, fields object) T) []T {
	if len(entries) == 0 {
		return nil
	}
	items := make([]T, 0, len(entries))
	for _, name := range sortedKeys(entries) {
		items = append(items, build(name, objectAt(entries, name)))
	}
	return items
}

// objectAt returns the map under a key, or nil.
//
// This function was written by an AI agent (Claude).
func objectAt(values object, key string) object {
	value, _ := values[key].(object)
	return value
}

// stringAt returns the string under a key, or an empty string.
//
// This function was written by an AI agent (Claude).
func stringAt(values object, key string) string {
	value, _ := values[key].(string)
	return value
}

// boolAt returns the boolean under a key, or the default when the key is
// missing.
//
// This function was written by an AI agent (Claude).
func boolAt(values object, key string, fallback bool) bool {
	value, isBool := values[key].(bool)
	if !isBool {
		return fallback
	}
	return value
}

// intAt returns the whole number under a key, or 0. The schema accepts a
// whole number written with a decimal point, such as 3.0, which YAML reads
// as a float.
//
// This function was written by an AI agent (Claude).
func intAt(values object, key string) int {
	switch value := values[key].(type) {
	case int:
		return value
	case float64:
		return int(value)
	default:
		return 0
	}
}

// stringsAt returns the list of strings under a key, or nil.
//
// This function was written by an AI agent (Claude).
func stringsAt(values object, key string) []string {
	items, _ := values[key].([]any)
	if len(items) == 0 {
		return nil
	}
	texts := make([]string, 0, len(items))
	for _, item := range items {
		text, _ := item.(string)
		texts = append(texts, text)
	}
	return texts
}

// scheduleField returns a field of a schedule as the text the user wrote: a
// number, which the schema allows, becomes its decimal text, also when it is
// written with a decimal point, such as 6.0.
//
// This function was written by an AI agent (Claude).
func scheduleField(values object, key string) string {
	if text, isString := values[key].(string); isString {
		return text
	}
	return fmt.Sprint(values[key])
}

// scheduleAt returns the schedule under a key, or nil when the key is
// missing.
//
// This function was written by an AI agent (Claude).
func scheduleAt(values object, key string) *domain.Schedule {
	fields := objectAt(values, key)
	if fields == nil {
		return nil
	}
	return &domain.Schedule{
		Weekday: scheduleField(fields, "weekday"),
		Hour:    scheduleField(fields, "hour"),
		Minute:  scheduleField(fields, "minute"),
	}
}

// buildAPI builds how Apothikarios reaches aptly.
//
// This function was written by an AI agent (Claude).
func buildAPI(fields object) domain.API {
	api := domain.API{URL: stringAt(fields, "url"), Socket: stringAt(fields, "socket")}
	if credentials := objectAt(fields, "credentials"); credentials != nil {
		api.Credentials = &domain.Credentials{
			Username: stringAt(credentials, "username"),
			Password: stringAt(credentials, "password"),
		}
	}
	return api
}

// buildRetention builds the snapshot_retention of a resource, or nil when it
// has none.
//
// This function was written by an AI agent (Claude).
func buildRetention(fields object) *domain.Retention {
	retention := objectAt(fields, "snapshot_retention")
	if retention == nil {
		return nil
	}
	return &domain.Retention{KeepLast: intAt(retention, "keep_last"), KeepDays: intAt(retention, "keep_days")}
}

// buildSnapshotPolicy builds when the snapshots of a mirror or a local repo
// are created.
//
// This function was written by an AI agent (Claude).
func buildSnapshotPolicy(fields object) domain.SnapshotPolicy {
	return domain.SnapshotPolicy{
		Trigger:  domain.SnapshotTrigger(stringAt(fields, "snapshot_trigger")),
		Schedule: scheduleAt(fields, "snapshot_schedule"),
	}
}

// buildSelection builds which snapshots of a mirror or a local repo are used,
// latest by default.
//
// This function was written by an AI agent (Claude).
func buildSelection(fields object) domain.SnapshotSelection {
	mode := domain.SelectionMode(stringAt(fields, "snapshots"))
	if mode == "" {
		mode = domain.SelectLatest
	}
	return domain.SnapshotSelection{Mode: mode, Last: intAt(fields, "last"), List: stringsAt(fields, "list")}
}

// mergeRuleAt returns the merge rule under merge_rule, source_order by
// default.
//
// This function was written by an AI agent (Claude).
func mergeRuleAt(fields object) domain.MergeRule {
	rule := domain.MergeRule(stringAt(fields, "merge_rule"))
	if rule == "" {
		return domain.MergeRuleSourceOrder
	}
	return rule
}

// buildLocalRepo builds a local repo.
//
// This function was written by an AI agent (Claude).
func buildLocalRepo(name string, fields object) domain.LocalRepo {
	return domain.LocalRepo{
		Name:                   name,
		PackagesFolder:         stringAt(fields, "packages_folder"),
		MaintainSyncWithFolder: boolAt(fields, "maintain_sync_with_folder", false),
		Snapshots:              buildSnapshotPolicy(fields),
		Retention:              buildRetention(fields),
		CleanSchedule:          scheduleAt(fields, "snapshot_clean_schedule"),
		Comment:                stringAt(fields, "comment"),
	}
}

// buildMirror builds a mirror.
//
// This function was written by an AI agent (Claude).
func buildMirror(name string, fields object) domain.Mirror {
	original := objectAt(fields, "original_repo")
	return domain.Mirror{
		Name: name,
		Original: domain.OriginalRepo{
			URL:             stringAt(original, "url"),
			Distribution:    stringAt(original, "distribution"),
			Components:      stringsAt(original, "components"),
			Architectures:   stringsAt(original, "architectures"),
			DownloadSources: boolAt(original, "download_sources", false),
		},
		VerifySignatures: boolAt(fields, "verify_signatures", true),
		UpdateSchedule:   scheduleAt(fields, "update_schedule"),
		Snapshots:        buildSnapshotPolicy(fields),
		Retention:        buildRetention(fields),
		CleanSchedule:    scheduleAt(fields, "snapshot_clean_schedule"),
		Comment:          stringAt(fields, "comment"),
	}
}

// originAt returns the resource that a merge source or a publication
// component names with one of the given kinds, or nil when it names none.
//
// This function was written by an AI agent (Claude).
func originAt(fields object, kinds map[string]domain.ResourceKind) *domain.ResourceRef {
	for _, key := range sortedKeys(kinds) {
		if name := stringAt(fields, key); name != "" {
			return &domain.ResourceRef{Kind: kinds[key], Name: name}
		}
	}
	return nil
}

// sourceKinds are the keys that name the origin of a merge source.
var sourceKinds = map[string]domain.ResourceKind{
	"mirror":     domain.KindMirror,
	"local_repo": domain.KindLocalRepo,
}

// componentKinds are the keys that name the origin of a publication
// component.
var componentKinds = map[string]domain.ResourceKind{
	"mirror":     domain.KindMirror,
	"local_repo": domain.KindLocalRepo,
	"merge":      domain.KindMerge,
}

// buildMerge builds a merge, with its sources in the order of the file.
//
// This function was written by an AI agent (Claude).
func buildMerge(name string, fields object) domain.Merge {
	items, _ := fields["sources"].([]any)
	sources := make([]domain.MergeSource, 0, len(items))
	for _, item := range items {
		source, _ := item.(object)
		merged := domain.MergeSource{Selection: buildSelection(source)}
		if origin := originAt(source, sourceKinds); origin != nil {
			merged.Origin = *origin
		}
		sources = append(sources, merged)
	}
	return domain.Merge{
		Name:                    name,
		Sources:                 sources,
		Rule:                    mergeRuleAt(fields),
		RegenerateOnNewSnapshot: boolAt(fields, "regenerate_on_new_snapshot", false),
		Retention:               buildRetention(fields),
		CleanSchedule:           scheduleAt(fields, "snapshot_clean_schedule"),
		Comment:                 stringAt(fields, "comment"),
	}
}

// buildComponent builds a component of a publication.
//
// This function was written by an AI agent (Claude).
func buildComponent(name string, fields object) domain.Component {
	return domain.Component{
		Name:           name,
		Origin:         originAt(fields, componentKinds),
		PromotedFrom:   stringAt(fields, "promoted_from"),
		Selection:      buildSelection(fields),
		Rule:           mergeRuleAt(fields),
		PinnedSnapshot: stringAt(fields, "pinned_snapshot"),
	}
}

// buildPublication builds a publication. sign: false makes it unsigned
// (REQ-063); otherwise it is signed with signing_key.
//
// This function was written by an AI agent (Claude).
func buildPublication(name string, fields object) domain.Publication {
	signing := domain.PublicationSigning{Key: stringAt(fields, "signing_key")}
	if !boolAt(fields, "sign", true) {
		signing = domain.PublicationSigning{Unsigned: true}
	}
	return domain.Publication{
		Name:         name,
		Prefix:       stringAt(fields, "prefix"),
		Distribution: stringAt(fields, "distribution"),
		Update: domain.UpdatePolicy{
			Trigger:  domain.UpdateTrigger(stringAt(fields, "update_trigger")),
			Schedule: scheduleAt(fields, "update_schedule"),
		},
		Components: buildEach(objectAt(fields, "components"), buildComponent),
		Signing:    signing,
		Comment:    stringAt(fields, "comment"),
	}
}

// buildGPG builds the signing keys and the verification keys.
//
// This function was written by an AI agent (Claude).
func buildGPG(fields object) domain.GPG {
	verification := objectAt(fields, "verification_keys")
	return domain.GPG{
		SigningKeys: buildEach(objectAt(fields, "signing_keys"), func(name string, key object) domain.SigningKey {
			return domain.SigningKey{
				Name:           name,
				KeyID:          stringAt(key, "key_id"),
				PassphraseFile: stringAt(key, "passphrase_file"),
				Keyring:        stringAt(key, "keyring"),
				SecretKeyring:  stringAt(key, "secret_keyring"),
			}
		}),
		Verification: domain.VerificationKeys{
			Keys: buildEach(objectAt(verification, "keys"), func(name string, key object) domain.VerificationKey {
				return domain.VerificationKey{
					Name:       name,
					KeyIDs:     stringsAt(key, "key_ids"),
					Keyserver:  stringAt(key, "keyserver"),
					ArmoredKey: stringAt(key, "armored_key"),
				}
			}),
			ReportUnmanaged: boolAt(verification, "report_unmanaged_keys", true),
		},
	}
}

// buildWebhooks builds the webhooks.
//
// This function was written by an AI agent (Claude).
func buildWebhooks(fields object) domain.Webhooks {
	return domain.Webhooks{
		Endpoints: buildEach(objectAt(fields, "endpoints"), func(name string, endpoint object) domain.WebhookEndpoint {
			return domain.WebhookEndpoint{Name: name, URL: stringAt(endpoint, "url"), Comment: stringAt(endpoint, "comment")}
		}),
		Retries:                intAt(fields, "retries"),
		NotifyFailedExecutions: boolAt(fields, "notify_failed_executions", false),
	}
}
