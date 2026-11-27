//go:build e2e

package tests

import "testing"

func TestCreatePostsTheObjectToTheCollection(t *testing.T) {
	given, when, then := scenario(t)

	given.
		a_cluster("test")

	when.
		the_action_is_executed("create", `{
			"ctx": "test",
			"path": "/api/v1/namespaces/default/configmaps",
			"object": {"apiVersion": "v1", "kind": "ConfigMap", "metadata": {"name": "a", "namespace": "default"}}
		}`)

	then.
		there_is_no_error().and().
		the_cluster_received("POST", "/api/v1/namespaces/default/configmaps").and().
		the_received_body_contains("metadata.name", "a")
}

func TestCreateOnASubresourceTakesTheNameFromThePath(t *testing.T) {
	given, when, then := scenario(t)

	given.
		a_cluster("test")

	when.
		the_action_is_executed("create", `{
			"ctx": "test",
			"path": "/api/v1/namespaces/default/pods/web/eviction",
			"object": {"apiVersion": "policy/v1", "kind": "Eviction"}
		}`)

	then.
		there_is_no_error().and().
		the_cluster_received("POST", "/api/v1/namespaces/default/pods/web/eviction").and().
		the_received_body_contains("metadata.name", "web")
}

func TestCreateOnASubresourceRejectsAnObjectNamedDifferently(t *testing.T) {
	given, when, then := scenario(t)

	given.
		a_cluster("test")

	when.
		the_action_is_executed("create", `{
			"ctx": "test",
			"path": "/api/v1/namespaces/default/pods/web/eviction",
			"object": {"apiVersion": "policy/v1", "kind": "Eviction", "metadata": {"name": "other"}}
		}`)

	then.
		the_error_contains(`object name "other" does not match path`).and().
		the_cluster_received_nothing()
}

func TestCreateRejectsAPathNamingAResource(t *testing.T) {
	given, when, then := scenario(t)

	given.
		a_cluster("test")

	when.
		the_action_is_executed("create", `{
			"ctx": "test",
			"path": "/api/v1/namespaces/default/configmaps/a",
			"object": {"apiVersion": "v1", "kind": "ConfigMap"}
		}`)

	then.
		the_error_contains("path must name a collection or a subresource").and().
		the_cluster_received_nothing()
}

func TestPatchOnTheScaleSubresource(t *testing.T) {
	given, when, then := scenario(t)

	given.
		a_cluster("test")

	when.
		the_action_is_executed("patch", `{
			"ctx": "test",
			"path": "/apis/apps/v1/namespaces/default/deployments/web/scale",
			"type": "merge",
			"patch": {"spec": {"replicas": 3}}
		}`)

	then.
		there_is_no_error().and().
		the_cluster_received("PATCH", "/apis/apps/v1/namespaces/default/deployments/web/scale").and().
		the_received_content_type_is("application/merge-patch+json").and().
		the_received_body_contains("spec.replicas", "3")
}

func TestDeleteSendsTheDeleteOptions(t *testing.T) {
	given, when, then := scenario(t)

	given.
		a_cluster("test")

	when.
		the_action_is_executed("delete", `{
			"ctx": "test",
			"path": "/api/v1/namespaces/default/pods/web",
			"propagationPolicy": "Foreground",
			"gracePeriodSeconds": 0
		}`)

	then.
		there_is_no_error().and().
		the_cluster_received("DELETE", "/api/v1/namespaces/default/pods/web").and().
		the_received_body_contains("propagationPolicy", "Foreground").and().
		the_received_body_contains("gracePeriodSeconds", "0")
}

func TestDeleteRejectsAnUnknownPropagationPolicy(t *testing.T) {
	given, when, then := scenario(t)

	given.
		a_cluster("test")

	when.
		the_action_is_executed("delete", `{
			"ctx": "test",
			"path": "/api/v1/namespaces/default/pods/web",
			"propagationPolicy": "Sometimes"
		}`)

	then.
		the_error_contains("unknown propagationPolicy: Sometimes").and().
		the_cluster_received_nothing()
}

func TestDeleteRejectsASubresourcePath(t *testing.T) {
	given, when, then := scenario(t)

	given.
		a_cluster("test")

	when.
		the_action_is_executed("delete", `{
			"ctx": "test",
			"path": "/apis/apps/v1/namespaces/default/deployments/web/scale"
		}`)

	then.
		the_error_contains("path must name a resource").and().
		the_cluster_received_nothing()
}

func TestGetRejectsASubresourcePath(t *testing.T) {
	given, when, then := scenario(t)

	given.
		a_cluster("test")

	when.
		the_jsonnet_is_evaluated(`
			local k = import 'main.libsonnet';
			k.get('test', '/apis/apps/v1/namespaces/default/deployments/web/scale')._failure
		`)

	then.
		there_is_no_error().and().
		the_output_is(`{"code": 400, "reason": "BadRequest", "message": "subresource paths cannot be read: \"/apis/apps/v1/namespaces/default/deployments/web/scale\""}`)
}
