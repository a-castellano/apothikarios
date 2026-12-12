package config

import (
	"strconv"

	"go.yaml.in/yaml/v3"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// tagString is the YAML tag of a text.
const tagString = "!!str"

// PublicationFragment writes a publication as a fragment of the
// configuration file, under publications and its name, with the keys of
// decision 0002 in the order of the schema, so that the user can copy it,
// or part of it, into the configuration (REQ-102). Optional settings with
// their default value are left out, as a user would write them.
//
// This function was written by an AI agent (Claude).
func PublicationFragment(publication domain.Publication) (string, error) {
	fields := mapping()
	addString(fields, "prefix", publication.Prefix)
	addString(fields, "distribution", publication.Distribution)
	if publication.Signing.Unsigned {
		add(fields, "sign", scalar("!!bool", "false"))
	} else {
		addString(fields, "signing_key", publication.Signing.Key)
	}
	addString(fields, "update_trigger", string(publication.Update.Trigger))
	if schedule := publication.Update.Schedule; schedule != nil {
		add(fields, "update_schedule", scheduleNode(*schedule))
	}
	if len(publication.Components) > 0 {
		components := mapping()
		for _, component := range publication.Components {
			add(components, component.Name, componentNode(component))
		}
		add(fields, "components", components)
	}
	addString(fields, "comment", publication.Comment)

	publications := mapping()
	add(publications, publication.Name, fields)
	root := mapping()
	add(root, "publications", publications)
	text, err := yaml.Marshal(root)
	if err != nil {
		return "", err
	}
	return string(text), nil
}

// componentNode returns the settings of a component of a publication.
//
// This function was written by an AI agent (Claude).
func componentNode(component domain.Component) *yaml.Node {
	fields := mapping()
	if component.Origin != nil {
		addString(fields, string(component.Origin.Kind), component.Origin.Name)
	}
	addString(fields, "promoted_from", component.PromotedFrom)
	if mode := component.Selection.Mode; mode != "" && mode != domain.SelectLatest {
		addString(fields, "snapshots", string(mode))
	}
	if component.Selection.Last > 0 {
		add(fields, "last", scalar("!!int", strconv.Itoa(component.Selection.Last)))
	}
	if len(component.Selection.List) > 0 {
		list := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
		for _, name := range component.Selection.List {
			list.Content = append(list.Content, scalar(tagString, name))
		}
		add(fields, "list", list)
	}
	if rule := component.Rule; rule != "" && rule != domain.MergeRuleSourceOrder {
		addString(fields, "merge_rule", string(rule))
	}
	addString(fields, "pinned_snapshot", component.PinnedSnapshot)
	return fields
}

// scheduleNode returns a schedule with its three fields as text, which
// the schema accepts for every field (decision 0003).
//
// This function was written by an AI agent (Claude).
func scheduleNode(schedule domain.Schedule) *yaml.Node {
	fields := mapping()
	add(fields, "weekday", scalar(tagString, schedule.Weekday))
	add(fields, "hour", scalar(tagString, schedule.Hour))
	add(fields, "minute", scalar(tagString, schedule.Minute))
	return fields
}

// mapping returns an empty YAML mapping.
//
// This function was written by an AI agent (Claude).
func mapping() *yaml.Node {
	return &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
}

// scalar returns a YAML scalar with the given tag.
//
// This function was written by an AI agent (Claude).
func scalar(tag, value string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: tag, Value: value}
}

// add adds a key and its value to a mapping.
//
// This function was written by an AI agent (Claude).
func add(fields *yaml.Node, key string, value *yaml.Node) {
	fields.Content = append(fields.Content, scalar(tagString, key), value)
}

// addString adds a key with a text value to a mapping, unless the value is
// empty.
//
// This function was written by an AI agent (Claude).
func addString(fields *yaml.Node, key, value string) {
	if value != "" {
		add(fields, key, scalar(tagString, value))
	}
}
