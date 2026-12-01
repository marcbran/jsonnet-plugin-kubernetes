package kubernetes

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/marcbran/jpoet/pkg/jpoet"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/dynamic"
)

var patchTypes = map[string]types.PatchType{
	"strategic": types.StrategicMergePatchType,
	"merge":     types.MergePatchType,
	"json":      types.JSONPatchType,
}

var propagationPolicies = map[string]metav1.DeletionPropagation{
	"Foreground": metav1.DeletePropagationForeground,
	"Background": metav1.DeletePropagationBackground,
	"Orphan":     metav1.DeletePropagationOrphan,
}

func Patch(clients *clientRegistry) jpoet.ActionFunc {
	return func(ctx context.Context, data map[string]any) (string, error) {
		patchType, err := resolvePatchType(data)
		if err != nil {
			return "", err
		}
		patch, ok := data["patch"]
		if !ok {
			return "", fmt.Errorf("patch is required")
		}
		body, err := json.Marshal(patch)
		if err != nil {
			return "", err
		}
		target, err := resolveTarget(clients, data)
		if err != nil {
			return "", err
		}
		if target.name == "" {
			return "", fmt.Errorf("path must name a resource: %q", target.path)
		}
		return applyPatch(ctx, target, patchType, body)
	}
}

func Delete(clients *clientRegistry) jpoet.ActionFunc {
	return func(ctx context.Context, data map[string]any) (string, error) {
		opts, err := resolveDeleteOptions(data)
		if err != nil {
			return "", err
		}
		target, err := resolveTarget(clients, data)
		if err != nil {
			return "", err
		}
		if target.name == "" || target.subresource != "" {
			return "", fmt.Errorf("path must name a resource: %q", target.path)
		}
		err = target.resource.Delete(ctx, target.name, opts)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("deleted %s", target.name), nil
	}
}

func Create(clients *clientRegistry) jpoet.ActionFunc {
	return func(ctx context.Context, data map[string]any) (string, error) {
		raw, ok := data["object"].(map[string]any)
		if !ok {
			return "", fmt.Errorf("object is required and must be an object")
		}
		target, err := resolveTarget(clients, data)
		if err != nil {
			return "", err
		}
		obj := &unstructured.Unstructured{Object: raw}
		var subresources []string
		switch {
		case target.name == "":
		case target.subresource != "":
			if obj.GetName() == "" {
				obj.SetName(target.name)
			}
			if obj.GetName() != target.name {
				return "", fmt.Errorf("object name %q does not match path %q", obj.GetName(), target.path)
			}
			subresources = []string{target.subresource}
		default:
			return "", fmt.Errorf("path must name a collection or a subresource: %q", target.path)
		}
		out, err := target.resource.Create(ctx, obj, metav1.CreateOptions{}, subresources...)
		if err != nil {
			return "", err
		}
		result, err := json.Marshal(out.Object)
		if err != nil {
			return "", err
		}
		return string(result), nil
	}
}

type target struct {
	path        string
	resource    dynamic.ResourceInterface
	name        string
	subresource string
}

func applyPatch(ctx context.Context, t target, patchType types.PatchType, body []byte) (string, error) {
	var subresources []string
	if t.subresource != "" {
		subresources = []string{t.subresource}
	}
	out, err := t.resource.Patch(ctx, t.name, patchType, body, metav1.PatchOptions{}, subresources...)
	if err != nil {
		return "", err
	}
	result, err := json.Marshal(out.Object)
	if err != nil {
		return "", err
	}
	return string(result), nil
}

func resolveTarget(clients *clientRegistry, data map[string]any) (target, error) {
	contextName, err := stringField(data, "ctx")
	if err != nil {
		return target{}, err
	}
	path, err := stringField(data, "path")
	if err != nil {
		return target{}, err
	}
	gvr, namespace, name, subresource, err := parsePath(path)
	if err != nil {
		return target{}, err
	}
	cl, err := clients.get(contextName)
	if err != nil {
		return target{}, err
	}
	t := target{path: path, name: name, subresource: subresource}
	if namespace == "" {
		t.resource = cl.dynamic.Resource(gvr)
	} else {
		t.resource = cl.dynamic.Resource(gvr).Namespace(namespace)
	}
	return t, nil
}

func resolvePatchType(data map[string]any) (types.PatchType, error) {
	raw, ok := data["type"]
	if !ok {
		return types.StrategicMergePatchType, nil
	}
	name, ok := raw.(string)
	if !ok {
		return "", fmt.Errorf("type must be a string")
	}
	patchType, ok := patchTypes[name]
	if !ok {
		return "", fmt.Errorf("unknown patch type: %s", name)
	}
	return patchType, nil
}

func resolveDeleteOptions(data map[string]any) (metav1.DeleteOptions, error) {
	var opts metav1.DeleteOptions
	if raw, ok := data["propagationPolicy"]; ok && raw != nil {
		name, ok := raw.(string)
		if !ok {
			return opts, fmt.Errorf("propagationPolicy must be a string")
		}
		policy, ok := propagationPolicies[name]
		if !ok {
			return opts, fmt.Errorf("unknown propagationPolicy: %s", name)
		}
		opts.PropagationPolicy = &policy
	}
	if raw, ok := data["gracePeriodSeconds"]; ok && raw != nil {
		seconds, ok := raw.(float64)
		if !ok || seconds < 0 || seconds != float64(int64(seconds)) {
			return opts, fmt.Errorf("gracePeriodSeconds must be a whole number of at least 0")
		}
		value := int64(seconds)
		opts.GracePeriodSeconds = &value
	}
	return opts, nil
}

func stringField(data map[string]any, key string) (string, error) {
	raw, ok := data[key]
	if !ok {
		return "", fmt.Errorf("%s is required", key)
	}
	value, ok := raw.(string)
	if !ok {
		return "", fmt.Errorf("%s must be a string", key)
	}
	return value, nil
}
