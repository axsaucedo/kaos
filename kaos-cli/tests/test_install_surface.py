from types import SimpleNamespace
from unittest.mock import patch

import yaml
from typer.testing import CliRunner

from kaos_cli.main import app


runner = CliRunner()


def test_new_install_flags_wire_existing_auth_behavior(tmp_path):
    with patch("kaos_cli.system.install_command") as install:
        result = runner.invoke(
            app,
            [
                "system", "install", "--gateway-enabled", "--gateway-strict",
                "--authz-enabled", "--agent-auth", "oidc", "--user-auth", "keycloak",
            ],
        )
    assert result.exit_code == 0, result.output
    kwargs = install.call_args.kwargs
    assert kwargs["gateway_api_strict"] is True
    assert kwargs["identity_provider"] == "oidc"
    assert kwargs["pdp_enabled"] is True
    assert kwargs["user_auth"] is True


def test_keycloak_agent_auth_alias_wires_oidc_behavior():
    with patch("kaos_cli.system.install_command") as install:
        oidc_result = runner.invoke(
            app,
            ["system", "install", "--agent-auth", "oidc"],
        )
        oidc_kwargs = install.call_args.kwargs
        keycloak_result = runner.invoke(
            app,
            ["system", "install", "--agent-auth", "keycloak"],
        )
        keycloak_kwargs = install.call_args.kwargs
    assert oidc_result.exit_code == 0, oidc_result.output
    assert keycloak_result.exit_code == 0, keycloak_result.output
    assert keycloak_kwargs == oidc_kwargs


def test_create_cli_config_contents(monkeypatch, tmp_path):
    monkeypatch.chdir(tmp_path)
    with patch("kaos_cli.system.install_command"):
        result = runner.invoke(
            app,
            [
                "system", "install", "--gateway-enabled", "--authz-enabled",
                "--user-auth", "keycloak", "--create-cli-config",
            ],
        )
    assert result.exit_code == 0, result.output
    data = yaml.safe_load((tmp_path / ".kaos-config.yaml").read_text())
    assert data["gateway"]["through_gateway"] is True
    assert data["gateway"]["address"].startswith("http://kaos-gateway.")
    assert data["auth"]["client_id"] == "kaos"
    assert data["auth"]["realm"] == "kaos"
    assert data["auth"]["broker_url"].endswith(":8000")
    assert data["auth"]["broker_admin_url"].endswith(":14000/api")
    assert data["namespace"] == "kaos-system"


def test_system_status_component_table():
    items = []
    for name, ready, replicas in [
        ("envoy-gateway", 1, 1), ("keycloak", 1, 1),
        ("kaos-pdp", 2, 2), ("kaos-operator-controller-manager", 1, 1),
    ]:
        items.append({
            "metadata": {"name": name},
            "spec": {"replicas": replicas},
            "status": {"readyReplicas": ready},
        })
    completed = SimpleNamespace(returncode=0, stdout=__import__("json").dumps({"items": items}), stderr="")
    with patch("kaos_cli.system.status.subprocess.run", return_value=completed):
        result = runner.invoke(app, ["system", "status"])
    assert result.exit_code == 0
    assert "gateway           ready" in result.output
    assert "login service     ready   (keycloak)" in result.output
    assert "access-control    ready   (2/2 replicas)" in result.output
    assert "sync service      ready" in result.output


def test_access_control_off_scales_pdp_to_zero():
    completed = SimpleNamespace(returncode=0, stdout="", stderr="")
    with patch("kaos_cli.system.subprocess.run", return_value=completed) as run:
        result = runner.invoke(app, ["system", "access-control", "--off"])
    assert result.exit_code == 0, result.output
    assert result.output.strip() == "✓ access-control off"
    assert run.call_args_list[0].args[0] == [
        "kubectl", "scale", "deployment/kaos-pdp", "-n", "kaos-system", "--replicas=0"
    ]


def _kubectl_and_helm(monkeypatch, *, helm=None, kubectl=None):
    """Replace both programs and return the kubectl calls."""
    calls = []
    ok = SimpleNamespace(returncode=0, stdout="crds", stderr="")

    def run_kubectl(args, check=True, **kwargs):
        calls.append(args)
        return (kubectl or (lambda _: ok))(args)

    monkeypatch.setattr("kaos_cli.install.check_helm_installed", lambda: True)
    monkeypatch.setattr("kaos_cli.install._run_kubectl", run_kubectl)
    monkeypatch.setattr(
        "kaos_cli.install.run_helm_command",
        lambda args, check=True: (helm or (lambda _: ok))(args),
    )
    return calls


def test_install_keeps_the_gateway_crds_of_others_when_the_apply_fails(monkeypatch):
    from kaos_cli.install import _install_gateway_api

    failed = SimpleNamespace(returncode=1, stdout="", stderr="connection reset")
    calls = _kubectl_and_helm(monkeypatch, kubectl=lambda _: failed)

    assert _install_gateway_api() is False
    assert [args for args in calls if args[0] == "delete"] == []


def test_uninstall_deletes_nothing_when_the_release_is_not_there(monkeypatch):
    missing = SimpleNamespace(
        returncode=1, stdout="", stderr="Error: release: not found"
    )
    calls = _kubectl_and_helm(monkeypatch, helm=lambda _: missing)

    result = runner.invoke(app, ["system", "uninstall", "-n", "kaos-sytem"])

    assert result.exit_code == 1
    assert "not found in namespace 'kaos-sytem'" in result.output
    assert calls == []


def test_uninstall_asks_before_it_deletes_the_resources_of_all_namespaces(monkeypatch):
    calls = _kubectl_and_helm(monkeypatch)

    refused = runner.invoke(app, ["system", "uninstall"], input="n\n")

    assert "every Agent, MCPServer and ModelAPI in all namespaces" in refused.output
    assert calls == []

    accepted = runner.invoke(app, ["system", "uninstall", "--yes"])

    assert accepted.exit_code == 0, accepted.output
    assert ["delete", "agents"] in [args[:2] for args in calls]


def test_uninstall_says_that_the_memories_in_postgres_go(monkeypatch):
    _kubectl_and_helm(monkeypatch)

    refused = runner.invoke(
        app, ["system", "uninstall", "--pgvector-memory-enabled"], input="n\n"
    )

    assert "Postgres and all memories in it" in refused.output
