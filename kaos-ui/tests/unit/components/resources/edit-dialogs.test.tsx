import React from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';

const update = vi.hoisted(() => vi.fn());

vi.mock('@/contexts/KubernetesConnectionContext', () => ({
  useKubernetesConnection: () => ({
    updateAgent: update,
    updateMCPServer: update,
    updateModelAPI: update,
  }),
}));

vi.mock('@/stores/kubernetesStore', () => ({
  useKubernetesStore: () => ({ agents: [], mcpServers: [], modelAPIs: [], secrets: [] }),
}));

import { TooltipProvider } from '@/components/ui/tooltip';
import { AgentEditDialog } from '@/components/resources/AgentEditDialog';
import { MCPServerEditDialog } from '@/components/resources/MCPServerEditDialog';
import { ModelAPIEditDialog } from '@/components/resources/ModelAPIEditDialog';
import type { Agent, MCPServer, ModelAPI } from '@/types/kubernetes';

const metadata = { name: 'notes', namespace: 'demo', resourceVersion: '7' };
const container = {
  image: 'example/custom:1',
  command: ['run'],
  resources: { limits: { memory: '1Gi' } },
  env: [
    { name: 'PLAIN', value: 'x' },
    { name: 'MAYBE', valueFrom: { secretKeyRef: { name: 'keys', key: 'x', optional: true } } },
    { name: 'FROM_MAP', valueFrom: { configMapKeyRef: { name: 'settings', key: 'x' } } },
  ],
};
const common = {
  container,
  podSpec: { nodeSelector: { disk: 'ssd' } },
  telemetry: { enabled: true, endpoint: 'http://otel:4317' },
};

async function saved(dialog: React.ReactElement) {
  render(<TooltipProvider>{dialog}</TooltipProvider>);
  return save();
}

async function save() {
  fireEvent.click(screen.getByRole('button', { name: /^(Save|Update)/ }));
  await waitFor(() => expect(update).toHaveBeenCalled());
  return JSON.parse(JSON.stringify(update.mock.calls[0][0]));
}

afterEach(() => {
  cleanup();
  update.mockReset();
});

describe('saving an edit form without a change', () => {

  it('keeps every field of an agent', async () => {
    const agent = {
      apiVersion: 'kaos.tools/v1alpha1',
      kind: 'Agent',
      metadata,
      spec: {
        modelAPI: 'api',
        model: 'mock',
        agentNetwork: { expose: true },
        waitForDependencies: false,
        container,
        podSpec: common.podSpec,
        config: {
          description: 'keeps notes',
          systemPrompt: 'You keep notes.',
          telemetry: common.telemetry,
          memory: { enabled: true, type: 'remote', memoryStore: 'store', maxReadScope: 'user' },
          autonomous: { goal: 'tidy up', maxIterRuntimeSeconds: 0 },
          taskConfig: { maxIterations: 0, maxRuntimeSeconds: 0, maxToolCalls: 0 },
        },
      },
    } as unknown as Agent;

    expect(await saved(<AgentEditDialog agent={agent} open onClose={() => {}} />)).toEqual(agent);
  });

  it('keeps the optional key of a model API', async () => {
    const apiKey = { valueFrom: { secretKeyRef: { name: 'keys', key: 'api', optional: true } } };
    const modelAPI = {
      apiVersion: 'kaos.tools/v1alpha1',
      kind: 'ModelAPI',
      metadata,
      spec: { mode: 'Proxy', proxyConfig: { models: ['gpt'], apiKey } },
    } as unknown as ModelAPI;

    const { spec } = await saved(<ModelAPIEditDialog modelAPI={modelAPI} open onClose={() => {}} />);
    expect(spec.proxyConfig.apiKey).toEqual(apiKey);
  });

  it('keeps an agent reachable that names no network settings', async () => {
    const agent = {
      apiVersion: 'kaos.tools/v1alpha1',
      kind: 'Agent',
      metadata,
      spec: { modelAPI: 'api', model: 'mock' },
    } as unknown as Agent;

    const { spec } = await saved(<AgentEditDialog agent={agent} open onClose={() => {}} />);
    expect(spec.agentNetwork.expose).toBe(true);
    expect(spec.waitForDependencies).toBe(true);
  });

  it('keeps every field of an MCP server', async () => {
    const mcpServer = {
      apiVersion: 'kaos.tools/v1alpha1',
      kind: 'MCPServer',
      metadata,
      spec: { runtime: 'custom', gatewayRoute: { timeout: '30s', retries: 0 }, ...common },
    } as unknown as MCPServer;

    expect(await saved(<MCPServerEditDialog mcpServer={mcpServer} open onClose={() => {}} />)).toEqual(mcpServer);
  });

  it('keeps every field of a model API', async () => {
    const modelAPI = {
      apiVersion: 'kaos.tools/v1alpha1',
      kind: 'ModelAPI',
      metadata,
      spec: {
        mode: 'Proxy',
        proxyConfig: {
          models: ['*'],
          apiKey: { valueFrom: { configMapKeyRef: { name: 'keys', key: 'api' } } },
          configYaml: { fromSecretKeyRef: { name: 'litellm', key: 'config.yaml' } },
        },
        ...common,
      },
    } as unknown as ModelAPI;

    expect(await saved(<ModelAPIEditDialog modelAPI={modelAPI} open onClose={() => {}} />)).toEqual(modelAPI);
  });
});

describe('an edit form of an agent', () => {
  const agent = {
    apiVersion: 'kaos.tools/v1alpha1',
    kind: 'Agent',
    metadata,
    spec: { modelAPI: 'api', model: 'mock', config: { description: 'old', autonomous: { goal: 'tidy up' } } },
  } as unknown as Agent;
  const dialog = (value: Agent, open = true) => (
    <TooltipProvider>
      <AgentEditDialog agent={value} open={open} onClose={() => {}} />
    </TooltipProvider>
  );
  const description = () => screen.getByLabelText('Description');

  it('removes what the user empties', async () => {
    render(dialog(agent));
    fireEvent.change(description(), { target: { value: '' } });
    fireEvent.change(screen.getByDisplayValue('tidy up'), { target: { value: '' } });

    const { config } = (await save()).spec;

    expect(config).not.toHaveProperty('description');
    expect(config).not.toHaveProperty('autonomous');
  });

  it('keeps typed words when the page refreshes, and the version that they were typed on', async () => {
    const { rerender } = render(dialog(agent, false));
    rerender(dialog(agent));
    fireEvent.change(description(), { target: { value: 'typed' } });

    const refreshed = { ...agent, metadata: { ...metadata, resourceVersion: '8' } };
    rerender(dialog(refreshed));

    expect(description()).toHaveValue('typed');
    expect((await save()).metadata.resourceVersion).toBe('7');

    rerender(dialog(refreshed, false));
    rerender(dialog(refreshed));
    expect(description()).toHaveValue('old');
  });
});
