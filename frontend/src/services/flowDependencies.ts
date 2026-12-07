import { parseRequestJson } from '@/services/requestPin';
import type { APIDefinition, FlowBlock } from '@/models/workspace';

export class FlowDependencyError extends Error {
  constructor(readonly kind: 'missing' | 'cycle' | 'self', readonly path: string[]) {
    super(path.join(' → '));
  }
}

function originApis(api: APIDefinition, block?: FlowBlock): Set<string> {
  const method = api.method.trim().toUpperCase();
  const values = [api.path, api.auth.token, api.auth.apiKeyValue];
  if (method && method !== 'GET' && method !== 'HEAD') {
    const overrides = block?.bodyOverrides ?? {};
    const replaced = new Set(Object.keys(overrides).map((key) => key.trim()).filter(Boolean));
    if (!replaced.size) {
      values.push(api.rawBody);
    } else {
      try {
        const visit = (node: unknown, path: string): void => {
          if (replaced.has(path)) return;
          if (typeof node === 'string') values.push(node);
          else if (node && typeof node === 'object') {
            for (const [key, child] of Object.entries(node)) visit(child, path ? `${path}.${key}` : key);
          }
        };
        visit(parseRequestJson(api.rawBody), '');
      } catch {
        values.push(api.rawBody);
      }
    }
    values.push(...Object.values(overrides));
  }
  const headers = new Set(Object.keys(block?.headerOverrides ?? {}).map((key) => key.toLowerCase()));
  const query = new Set(Object.keys(block?.queryOverrides ?? {}).map((key) => key.toLowerCase()));
  values.push(...api.headers.filter((item) => item.enabled && item.key.trim() && !headers.has(item.key.toLowerCase())).map((item) => item.value));
  values.push(...api.queryParams.filter((item) => item.enabled && item.key.trim() && !query.has(item.key.toLowerCase())).map((item) => item.value));
  values.push(...Object.values(block?.headerOverrides ?? {}), ...Object.values(block?.queryOverrides ?? {}));

  const origins = new Set<string>();
  for (const value of values) {
    for (const match of (value ?? '').matchAll(/\{\{response:(_self|[a-z0-9-]+):[^{}]*\}\}/g)) {
      origins.add(match[1] === '_self' ? api.id : match[1]);
    }
  }
  return origins;
}

// Only reuse an enabled block if every forward jump into the target's
// preceding segment still reaches that block.
export function precedingApiBlocks(blocks: FlowBlock[], targetId: string): FlowBlock[] {
  const targetIndex = blocks.findIndex((block) => block.id === targetId);
  let first = 0;
  const indices = new Map(blocks.map((block, index) => [block.id, index]));
  for (const [index, block] of blocks.entries()) {
    if (!block.enabled || index >= targetIndex || !block.condition) continue;
    for (const action of [block.condition.onTrue, block.condition.onFalse]) {
      if (!action?.startsWith('jump:')) continue;
      const destination = indices.get(action.slice(5));
      if (destination !== undefined && destination > index && destination <= targetIndex) {
        first = Math.max(first, destination);
      }
    }
  }
  return blocks.slice(first, Math.max(first, targetIndex))
    .filter((block) => block.enabled && block.type === 'api' && block.apiId);
}

export async function planFlowDependencies(
  target: FlowBlock,
  alreadyBefore: FlowBlock[],
  load: (id: string) => Promise<APIDefinition>,
): Promise<APIDefinition[]> {
  if (!target.apiId || !target.enabled) return [];

  const stack: string[] = [];
  const ready = new Set<string>();
  const order: APIDefinition[] = [];
  const definitions = new Map<string, APIDefinition>();
  const availability = new Map<string, boolean>();

  async function definition(id: string): Promise<APIDefinition> {
    const cached = definitions.get(id);
    if (cached) return cached;
    try {
      const api = await load(id);
      definitions.set(id, api);
      return api;
    } catch {
      throw new FlowDependencyError('missing', [...stack, id]);
    }
  }

  async function hasPreceding(id: string, limit = alreadyBefore.length): Promise<boolean> {
    const key = id + ':' + limit;
    const cached = availability.get(key);
    if (cached !== undefined) return cached;
    for (let index = limit - 1; index >= 0; index--) {
      const block = alreadyBefore[index];
      if (block.apiId !== id) continue;
      const predecessors = originApis(await definition(id), block);
      let usable = true;
      for (const source of predecessors) {
        if (!(await hasPreceding(source, index))) {
          usable = false;
          break;
        }
      }
      if (usable) {
        availability.set(key, true);
        return true;
      }
    }
    availability.set(key, false);
    return false;
  }

  async function visit(id: string, root = false): Promise<void> {
    if (!root && (ready.has(id) || await hasPreceding(id))) return;
    if (stack.includes(id)) throw new FlowDependencyError('cycle', [...stack, id]);
    const api = await definition(id);

    stack.push(id);
    for (const source of originApis(api, root ? target : undefined)) {
      if (source === id && !ready.has(id) && !(await hasPreceding(id))) {
        throw new FlowDependencyError('self', [...stack]);
      }
      await visit(source);
    }
    stack.pop();
    ready.add(id);
    if (!root) order.push(api);
  }

  await visit(target.apiId, true);
  return order;
}
