export interface DockerRunParseResult {
    compose: string;
    warnings: string[];
    ignored: string[];
    errors: string[];
}

const valueFlags: Record<string, string> = {
    '--name': 'containerName',
    '--restart': 'restart',
    '--network': 'network',
    '--net': 'network',
    '--workdir': 'workdir',
    '--entrypoint': 'entrypoint',
    '--hostname': 'hostname',
    '--user': 'user',
    '--shm-size': 'shmSize',
    '--memory': 'memory',
    '-m': 'memory',
    '-p': 'ports',
    '--publish': 'ports',
    '-v': 'volumes',
    '--volume': 'volumes',
    '-e': 'env',
    '--env': 'env',
    '-l': 'labels',
    '--label': 'labels',
    '-w': 'workdir',
    '-u': 'user',
    '-h': 'hostname',
};

const shortValueFlags: Record<string, string> = {
    p: 'ports',
    v: 'volumes',
    e: 'env',
    l: 'labels',
    w: 'workdir',
    u: 'user',
    h: 'hostname',
    m: 'memory',
};

const ignoredFlags: Record<string, string> = {
    '-d': 'detach',
    '--detach': 'detach',
    '-i': 'interactive',
    '--interactive': 'interactive',
    '-t': 'tty',
    '--tty': 'tty',
};

const booleanFlags: Record<string, string> = {
    '--privileged': 'privileged',
};

const unsupportedValueFlags = new Set([
    '--platform',
    '--memory-swap',
    '--cpus',
    '--cpu-shares',
    '--pids-limit',
    '--device',
    '--dns',
    '--dns-search',
    '--dns-option',
    '--add-host',
    '--cap-add',
    '--cap-drop',
    '--ipc',
    '--pid',
    '--ulimit',
    '--log-driver',
    '--log-opt',
    '--tmpfs',
    '--health-cmd',
    '--health-interval',
    '--health-timeout',
    '--health-retries',
    '--health-start-period',
    '--mount',
    '--env-file',
    '--expose',
    '--link',
    '--volumes-from',
    '--security-opt',
    '--sysctl',
    '--group-add',
    '--mac-address',
    '--ip',
    '--network-alias',
    '--pull',
    '--label-file',
    '--stop-signal',
    '--stop-timeout',
    '--oom-kill-disable',
]);

function tokenize(input: string): string[] {
    const source = input.replace(/\\\r?\n/g, ' ');
    const tokens: string[] = [];
    let current = '';
    let quote: '"' | "'" | null = null;
    for (let i = 0; i < source.length; i++) {
        const char = source[i];
        if (quote) {
            if (char === quote) {
                quote = null;
                continue;
            }
            if (char === '\\' && quote === '"' && i + 1 < source.length) {
                current += source[++i];
                continue;
            }
            current += char;
            continue;
        }
        if (char === '"' || char === "'") {
            quote = char;
            continue;
        }
        if (char === '\\' && i + 1 < source.length) {
            current += source[++i];
            continue;
        }
        if (/\s/.test(char)) {
            if (current) {
                tokens.push(current);
                current = '';
            }
            continue;
        }
        current += char;
    }
    if (current) tokens.push(current);
    return tokens;
}

function quote(value: string): string {
    return JSON.stringify(value);
}

function looseScalar(value: string): string {
    return /^[A-Za-z0-9_./:@+-]+$/.test(value) ? value : quote(value);
}

function normalizePath(value: string): string {
    return value
        .replace(/`pwd`/g, '.')
        .replace(/\$\(pwd\)/g, '.')
        .replace(/\$\{PWD\}/g, '.')
        .replace(/\$PWD\b/g, '.');
}

function imageBaseName(image: string): string {
    const withoutDigest = image.split('@')[0];
    const slash = withoutDigest.lastIndexOf('/');
    const colon = withoutDigest.lastIndexOf(':');
    const withoutTag = colon > slash ? withoutDigest.slice(0, colon) : withoutDigest;
    return withoutTag.slice(withoutTag.lastIndexOf('/') + 1);
}

function isSafeServiceName(name: string): boolean {
    return /^[a-zA-Z0-9][a-zA-Z0-9._-]*$/.test(name);
}

export function parseDockerRun(input: string): DockerRunParseResult {
    const result: DockerRunParseResult = { compose: '', warnings: [], ignored: [], errors: [] };
    let tokens = tokenize(input.trim());
    if (tokens[0] === 'sudo') tokens = tokens.slice(1);
    if (tokens[0] === 'docker') tokens = tokens.slice(1);
    if (tokens[0] === 'run') tokens = tokens.slice(1);
    if (tokens.length === 0) {
        result.errors.push('empty');
        return result;
    }

    let containerName = '';
    let restart = '';
    let network = '';
    let workdir = '';
    let entrypoint = '';
    let hostname = '';
    let user = '';
    let privileged = false;
    let shmSize = '';
    let memory = '';
    const ports: string[] = [];
    const volumes: string[] = [];
    const env: string[] = [];
    const labels: string[] = [];
    let image = '';
    const command: string[] = [];

    const consumeValue = (key: string, value: string) => {
        switch (key) {
            case 'containerName':
                containerName = value;
                break;
            case 'restart':
                restart = value;
                break;
            case 'network':
                network = value;
                break;
            case 'workdir':
                workdir = normalizePath(value);
                break;
            case 'entrypoint':
                entrypoint = value;
                break;
            case 'hostname':
                hostname = value;
                break;
            case 'user':
                user = value;
                break;
            case 'shmSize':
                shmSize = value;
                break;
            case 'memory':
                memory = value;
                break;
            case 'ports':
                ports.push(value);
                break;
            case 'volumes':
                volumes.push(normalizePath(value));
                break;
            case 'env':
                env.push(value);
                break;
            case 'labels':
                labels.push(value);
                break;
            default:
                break;
        }
    };

    for (let i = 0; i < tokens.length; i++) {
        const token = tokens[i];
        if (image) {
            command.push(token);
            continue;
        }
        if (!token.startsWith('-') || token === '-') {
            image = token;
            continue;
        }

        let flag = token;
        let inlineValue: string | null = null;
        if (token.startsWith('--') && token.includes('=')) {
            const index = token.indexOf('=');
            flag = token.slice(0, index);
            inlineValue = token.slice(index + 1);
        } else if (!token.startsWith('--') && token.length > 2 && shortValueFlags[token[1]]) {
            flag = '-' + token[1];
            inlineValue = token.slice(2);
        }

        if (ignoredFlags[flag]) {
            result.ignored.push(flag);
            continue;
        }
        if (booleanFlags[flag]) {
            if (inlineValue === null || inlineValue === 'true') {
                if (booleanFlags[flag] === 'privileged') privileged = true;
            } else {
                result.warnings.push(token);
            }
            continue;
        }
        const key = valueFlags[flag];
        if (key) {
            let value = inlineValue;
            if (value === null) {
                if (i + 1 >= tokens.length) {
                    result.errors.push(`missing-value:${flag}`);
                    continue;
                }
                value = tokens[++i];
            }
            consumeValue(key, value);
            continue;
        }
        if (!flag.startsWith('--') && /^-[dit]+$/.test(flag)) {
            result.ignored.push(flag);
            continue;
        }
        if (unsupportedValueFlags.has(flag)) {
            if (inlineValue === null && i + 1 < tokens.length && !tokens[i + 1].startsWith('-')) {
                i++;
            }
            result.warnings.push(token);
            continue;
        }
        result.warnings.push(token);
    }

    if (!image) {
        result.errors.push('no-image');
        return result;
    }
    if (image.startsWith('-')) {
        result.errors.push('no-image');
        return result;
    }

    const baseName = imageBaseName(image);
    const serviceName = isSafeServiceName(containerName)
        ? containerName
        : isSafeServiceName(baseName)
          ? baseName
          : 'app';

    const lines: string[] = ['services:', `  ${serviceName}:`];
    const isBuiltinNetwork = ['host', 'bridge', 'none'].includes(network);

    if (shmSize || memory) {
        if (containerName) lines.push(`    container_name: ${looseScalar(containerName)}`);
        lines.push(`    image: ${looseScalar(image)}`);
        if (restart) lines.push(`    restart: ${looseScalar(restart)}`);
        if (shmSize) lines.push(`    shm_size: ${looseScalar(shmSize)}`);
        if (memory) lines.push(`    mem_limit: ${looseScalar(memory)}`);
        if (privileged) lines.push('    privileged: true');
        if (hostname) lines.push(`    hostname: ${looseScalar(hostname)}`);
        if (user) lines.push(`    user: ${looseScalar(user)}`);
        if (workdir) lines.push(`    working_dir: ${looseScalar(workdir)}`);
        if (entrypoint) lines.push(`    entrypoint: [${quote(entrypoint)}]`);
        if (command.length > 0) lines.push(`    command: [${command.map(quote).join(', ')}]`);
        if (ports.length > 0) lines.push('    ports:', ...ports.map((item) => `      - ${quote(item)}`));
        if (volumes.length > 0) lines.push('    volumes:', ...volumes.map((item) => `      - ${quote(item)}`));
        if (env.length > 0) lines.push('    environment:', ...env.map((item) => `      - ${quote(item)}`));
        if (labels.length > 0) lines.push('    labels:', ...labels.map((item) => `      - ${quote(item)}`));
        if (network && isBuiltinNetwork) {
            lines.push(`    network_mode: ${looseScalar(network)}`);
        } else if (network) {
            lines.push('    networks:', `      - ${quote(network)}`);
            lines.push('', 'networks:', `  ${network}:`, '    external: true');
        }
        result.compose = lines.join('\n') + '\n';
        return result;
    }

    lines.push(`    image: ${quote(image)}`);
    if (containerName) lines.push(`    container_name: ${quote(containerName)}`);
    if (restart) lines.push(`    restart: ${quote(restart)}`);
    if (privileged) lines.push('    privileged: true');
    if (hostname) lines.push(`    hostname: ${quote(hostname)}`);
    if (user) lines.push(`    user: ${quote(user)}`);
    if (workdir) lines.push(`    working_dir: ${quote(workdir)}`);
    if (entrypoint) lines.push(`    entrypoint: [${quote(entrypoint)}]`);
    if (command.length > 0) lines.push(`    command: [${command.map(quote).join(', ')}]`);
    if (ports.length > 0) lines.push('    ports:', ...ports.map((item) => `      - ${quote(item)}`));
    if (volumes.length > 0) lines.push('    volumes:', ...volumes.map((item) => `      - ${quote(item)}`));
    if (env.length > 0) lines.push('    environment:', ...env.map((item) => `      - ${quote(item)}`));
    if (labels.length > 0) lines.push('    labels:', ...labels.map((item) => `      - ${quote(item)}`));

    if (network && isBuiltinNetwork) {
        lines.push(`    network_mode: ${quote(network)}`);
    } else if (network) {
        lines.push('    networks:', `      - ${quote(network)}`);
        lines.push('', 'networks:', `  ${network}:`, '    external: true');
    }

    result.compose = lines.join('\n') + '\n';
    return result;
}
