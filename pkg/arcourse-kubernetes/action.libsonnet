local a = import 'arcourse-ui/main.libsonnet';
local kubernetes = import '../jsonnet-plugin-kubernetes/main.libsonnet';
local time = import 'time/main.libsonnet';

local location(node) =
  if std.objectHasAll(node, 'namespace') then ' in %s' % std.toString(node.namespace) else '';

local patch = a.action.node {
  path:: error 'patch requires a path',
  patchType:: 'strategic',
  patch:: error 'patch requires a patch',
  redirectTo:: null,
  requiredParams:: [],
  issues:: [],
  local params = std.get($, '_params', {}),
  local missing = [
    { param: name, message: 'is required' }
    for name in $.requiredParams
    if std.get(params, name, null) == null
  ],
  local issues = if std.length(missing) > 0 then missing else $.issues,
  _action:
    if std.length(issues) > 0 then { issues: issues }
    else {
      plugin: 'kubernetes',
      name: 'patch',
      data: { ctx: $.context, path: $.path, type: $.patchType, patch: $.patch },
    } + (if $.redirectTo == null then {} else { redirect: $.redirectTo }),
};

local restart = patch {
  resourcePath:: error 'restart requires a resourcePath',
  label:: error 'restart requires a label',
  path:: $.resourcePath,
  _summary: 'Restart %s%s' % [$.label, location($)],
  patch:: {
    spec: {
      template: {
        metadata: {
          annotations: {
            'kubectl.kubernetes.io/restartedAt': time.format(time.now(), '2006-01-02T15:04:05Z07:00'),
          },
        },
      },
    },
  },
};

local scale = patch {
  resourcePath:: error 'scale requires a resourcePath',
  label:: error 'scale requires a label',
  local replicas = std.get(std.get($, '_params', {}), 'replicas', null),
  path:: $.resourcePath + '/scale',
  patchType:: 'merge',
  requiredParams:: ['replicas'],
  issues::
    if replicas < 0 || std.floor(replicas) != replicas then [{ param: 'replicas', message: 'must be a whole number of at least 0' }]
    else [],
  _paramSpecs: [{ name: 'replicas', type: 'number', default: null }],
  _paramInitialValues:: {
    replicas: std.get(kubernetes.neat.get($.context, $.resourcePath).spec, 'replicas', 1),
  },
  _summary:
    if replicas == null then 'Scale %s%s' % [$.label, location($)]
    else 'Scale %s%s to %s replicas' % [$.label, location($), std.toString(replicas)],
  patch:: { spec: { replicas: replicas } },
};

{
  patch: { node: patch },
  restart: { node: restart },
  scale: { node: scale },
}
