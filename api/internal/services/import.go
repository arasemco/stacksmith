package services

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

func Import(content, pick string) (Spec, error) {
	var doc map[string]any
	if err := yaml.Unmarshal([]byte(content), &doc); err != nil {
		return Spec{}, err
	}
	services, _ := doc["services"].(map[string]any)
	if len(services) == 0 {
		return Spec{}, fmt.Errorf("the document defines no service")
	}
	name := strings.TrimSpace(pick)
	if name == "" {
		if len(services) > 1 {
			return Spec{}, fmt.Errorf("the document defines %d services, name the one to import", len(services))
		}
		for key := range services {
			name = key
		}
	}
	value, ok := services[name].(map[string]any)
	if !ok {
		return Spec{}, fmt.Errorf("no service %q in the document", name)
	}
	spec := Spec{Name: name, Image: imageRepository(stringOf(value["image"]))}
	if spec.Image == "" {
		return Spec{}, fmt.Errorf("service %q has no image", name)
	}
	spec.Restart = optionalVar(stringOf(value["restart"]), "RESTART")
	spec.PullPolicy = optionalVar(stringOf(value["pull_policy"]), "PULL_POLICY")
	spec.Command = commandText(value["command"])
	spec.Ports = listOf(value["ports"])
	spec.Volumes = importVolumes(value["volumes"])
	if build, ok := value["build"].(map[string]any); ok {
		b := &Build{
			Context:    stringOf(build["context"]),
			Dockerfile: stringOf(build["dockerfile"]),
			Target:     stringOf(build["target"]),
		}
		b.Args = mapOf(build["args"])
		b.CacheFrom = listOf(build["cache_from"])
		b.CacheTo = listOf(build["cache_to"])
		spec.Build = b
	}
	if environment := mapOf(value["environment"]); len(environment) > 0 {
		spec.Environment = environment
	}
	if labels := mapOf(value["labels"]); len(labels) > 0 {
		spec.Labels = labels
	}
	if health, ok := value["healthcheck"].(map[string]any); ok {
		spec.Healthcheck = &Healthcheck{
			Test:        healthTestOf(health["test"]),
			Interval:    stringOf(health["interval"]),
			Timeout:     stringOf(health["timeout"]),
			StartPeriod: stringOf(health["start_period"]),
		}
		if retries, ok := health["retries"].(int); ok {
			spec.Healthcheck.Retries = retries
		}
	}
	if deploy, ok := value["deploy"].(map[string]any); ok {
		d := &Deploy{}
		if replicas, ok := deploy["replicas"].(int); ok {
			d.Replicas = replicas
		}
		if resources, ok := deploy["resources"].(map[string]any); ok {
			if limits, ok := resources["limits"].(map[string]any); ok {
				d.CPUs = stringOf(limits["cpus"])
				d.Memory = stringOf(limits["memory"])
			}
		}
		spec.Deploy = d
	}
	spec.Configs = importConfigs(value["configs"], doc["configs"])
	spec.Secrets = importSecrets(value["secrets"], doc["secrets"])
	return spec, nil
}

func importVolumes(value any) []string {
	out := []string{}
	list, _ := value.([]any)
	for _, item := range list {
		switch typed := item.(type) {
		case string:
			if strings.TrimSpace(typed) != "" {
				out = append(out, typed)
			}
		case map[string]any:
			source := stringOf(typed["source"])
			target := stringOf(typed["target"])
			if target == "" {
				continue
			}
			if source == "" {
				out = append(out, target)
				continue
			}
			out = append(out, source+":"+target)
		}
	}
	return out
}

func mapOf(value any) map[string]string {
	out := map[string]string{}
	if raw, ok := value.(map[string]any); ok {
		for key, item := range raw {
			out[key] = stringOf(item)
		}
	}
	return out
}

func healthTestOf(value any) string {
	if list, ok := value.([]any); ok && len(list) == 2 && stringOf(list[0]) == "CMD-SHELL" {
		return stringOf(list[1])
	}
	return commandText(value)
}

func importConfigs(refs any, top any) []Config {
	configs := []Config{}
	topMap, _ := top.(map[string]any)
	list, _ := refs.([]any)
	for _, ref := range list {
		config := Config{}
		switch typed := ref.(type) {
		case string:
			config.Source = typed
		case map[string]any:
			config.Source = stringOf(typed["source"])
			config.Target = stringOf(typed["target"])
		}
		if config.Source == "" {
			continue
		}
		if entry, ok := topMap[config.Source].(map[string]any); ok {
			if file := stringOf(entry["file"]); file != "" {
				config.Type, config.File = "file", file
			} else {
				config.Type, config.Content = "content", stringOf(entry["content"])
			}
		} else {
			config.Type = "external"
		}
		configs = append(configs, config)
	}
	return configs
}

func importSecrets(refs any, top any) []Secret {
	secrets := []Secret{}
	topMap, _ := top.(map[string]any)
	list, _ := refs.([]any)
	for _, ref := range list {
		secret := Secret{}
		switch typed := ref.(type) {
		case string:
			secret.Source = typed
		case map[string]any:
			secret.Source = stringOf(typed["source"])
			secret.Target = stringOf(typed["target"])
		}
		if secret.Source == "" {
			continue
		}
		if entry, ok := topMap[secret.Source].(map[string]any); ok {
			if environment := stringOf(entry["environment"]); environment != "" {
				secret.Type, secret.Environment = "environment", environment
			} else {
				secret.Type, secret.File = "file", stringOf(entry["file"])
			}
		} else {
			secret.Type = "external"
		}
		secrets = append(secrets, secret)
	}
	return secrets
}
