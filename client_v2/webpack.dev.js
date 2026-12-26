import { merge } from 'webpack-merge';
import yaml from 'js-yaml';
import fs from 'fs';

import { BASE_URL } from './constants.js';
import common from './webpack.common.js';

const ZERO_HOST = '0.0.0.0';
const LOCALHOST = '127.0.0.1';
const DEFAULT_PORT = 80;

// importConfig reads the AdGuard Home YAML config and returns the web UI bind
// host and port.  The current schema (v23+) stores these in "http.address" as a
// single "host:port" string; older configs used top-level "bind_host" and
// "bind_port", which are kept as a fallback.
const importConfig = () => {
    const fallback = {
        bind_host: ZERO_HOST,
        bind_port: DEFAULT_PORT,
    };

    let doc;
    try {
        doc = yaml.load(fs.readFileSync('../AdGuardHome.yaml', 'utf8'));
    } catch (e) {
        console.error(e);
        return fallback;
    }

    if (!doc) {
        return fallback;
    }

    // Prefer the current "http.address" form ("host:port").
    const httpAddr = doc?.http?.address;
    if (typeof httpAddr === 'string' && httpAddr !== '') {
        const lastColon = httpAddr.lastIndexOf(':');
        if (lastColon > 0) {
            const host = httpAddr.slice(0, lastColon);
            const port = Number(httpAddr.slice(lastColon + 1));
            if (host !== '' && port > 0) {
                return { bind_host: host, bind_port: port };
            }
        }
    }

    // Fall back to the legacy top-level fields.
    return {
        bind_host: doc.bind_host,
        bind_port: doc.bind_port,
    };
};

const getDevServerConfig = (proxyUrl = BASE_URL) => {
    const { bind_host: host, bind_port: port } = importConfig();
    const { DEV_SERVER_PORT } = process.env;

    const devServerHost = host === ZERO_HOST ? LOCALHOST : host;
    const devServerPort = DEV_SERVER_PORT || port + 8000;

    return {
        hot: true,
        open: true,
        host: devServerHost,
        port: devServerPort,
        proxy: [
            {
                context: [`/${proxyUrl}`],
                target: `http://${devServerHost}:${port}`,
            },
        ],
    };
};

export default merge(common, {
    devtool: 'eval-source-map',
    ...(process.env.WEBPACK_DEV_SERVER ? { devServer: getDevServerConfig(BASE_URL) } : undefined),
});
