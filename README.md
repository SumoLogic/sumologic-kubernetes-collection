# sumologic-kubernetes-collection

This repo contains all the necessary resources to collect observability data from Kubernetes clusters and send it to Sumo Logic. Sumo Logic
leverages [CNCF](https://www.cncf.io) supported technology including [OpenTelemetry](https://opentelemetry.io),
[Prometheus](https://prometheus.io) and [Falco](https://www.falco.org/) to collect logs, metrics and traces from Kubernetes clusters. The
following diagram provides an overview of the collection process.

![overview](/images/overview-v4.png)

## Installation

Detailed instructions are available in our
[Installation Guides](https://www.sumologic.com/help/docs/send-data/kubernetes/install-helm-chart/).

## Documentation

Sumo Logic Helm Chart Version

### Supported versions

Below is a table with documentation for every supported minor release. EOL for the latest release will be six months after next minor
release.

| version                                                                                                   | planned end of life date |
| --------------------------------------------------------------------------------------------------------- | ------------------------ |
| [v6.7](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v6.5/docs/README.md)     | TBD                      |
| [v6.6](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v6.5/docs/README.md)     | 2027-07-12               |
| [v6.5](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v6.5/docs/README.md)     | 2027-06-12               |
| [v6.4](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v6.4/docs/README.md)     | 2027-05-30               |
| [v6.3](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v6.3/docs/README.md)     | 2027-05-17               |
| [v6.2](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v6.2/docs/README.md)     | 2027-05-03               |
| [v6.1](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v6.1/docs/README.md)     | 2027-04-27               |
| [v6.0](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v6.0/docs/README.md)     | 2027-04-23               |
| [v5.7](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v5.7/docs/README.md)     | 2027-04-07               |
| [v5.6](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v5.6/docs/README.md)     | 2027-03-30               |
| [v5.5](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v5.5/docs/README.md)     | 2027-02-28               |
| [v5.4](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v5.4/docs/README.md)     | 2027-02-24               |
| [v5.3.1](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v5.3.1/docs/README.md) | 2027-02-12               |
| [v5.3](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v5.3/docs/README.md)     | 2027-02-12               |
| [v5.2](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v5.2/docs/README.md)     | 2027-01-21               |
| [v5.1.1](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v5.1/docs/README.md)   | 2026-12-31               |
| [v5.1](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v5.1/docs/README.md)     | 2026-12-31               |
| [v5.0](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v5.0/docs/README.md)     | 2026-12-31               |
| [v4.28](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v4.28/docs/README.md)   | 2026-12-31               |
| [v4.27](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v4.27/docs/README.md)   | 2026-12-02               |
| [v4.26](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v4.26/docs/README.md)   | 2026-11-02               |
| [v4.25](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v4.25/docs/README.md)   | 2026-10-02               |
| [v4.24](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v4.24/docs/README.md)   | 2026-09-24               |
| [v4.23](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v4.23/docs/README.md)   | 2026-09-16               |
| [v4.22](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v4.22/docs/README.md)   | 2026-09-06               |
| [v4.21](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v4.21/docs/README.md)   | 2026-08-02               |
| [v4.20](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v4.20/docs/README.md)   | 2026-07-13               |
| [v4.19](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v4.19/docs/README.md)   | 2026-06-22               |
| [v4.18](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v4.18/docs/README.md)   | 2026-06-19               |

### Unsupported versions

| version                                                                                                   | end of life date |
| --------------------------------------------------------------------------------------------------------- | ---------------- |
| [v4.17](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v4.17/docs/README.md)   | 2026-05-03       |
| [v4.16](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v4.16/docs/README.md)   | 2026-04-14       |
| [v4.15](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v4.15/docs/README.md)   | 2026-03-04       |
| [v4.14](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v4.14/docs/README.md)   | 2026-01-09       |
| [v4.13](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v4.13/docs/README.md)   | 2025-12-04       |
| [v4.12](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v4.12/docs/README.md)   | 2025-10-14       |
| [v4.11](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v4.11/docs/README.md)   | 2025-08-13       |
| [v4.10](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v4.10/docs/README.md)   | 2025-04-01       |
| [v4.9](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v4.9/docs/README.md)     | 2025-02-01       |
| [v4.8](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v4.8/docs/README.md)     | 2025-01-01       |
| [v4.7](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v4.7/docs/README.md)     | 2024-12-07       |
| [v4.6](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v4.6/docs/README.md)     | 2024-10-10       |
| [v4.5](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v4.5/docs/README.md)     | 2024-09-27       |
| [v4.4](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v4.4/docs/README.md)     | 2024-08-22       |
| [v4.3](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v4.3/docs/README.md)     | 2024-07-24       |
| [v3.19](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v3.19/docs/README.md)   | 2024-08-21       |
| [v4.2](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v4.2/docs/README.md)     | 2024-06-13       |
| [v4.1](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v4.1/docs/README.md)     | 2024-05-27       |
| [v4.0](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v4.0/docs/README.md)     | 2024-05-03       |
| [v3.18](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v3.18/docs/README.md)   | 2024-04-20       |
| [v3.17](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v3.17/docs/README.md)   | 2024-04-20       |
| [v3.16](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v3.16/docs/README.md)   | 2024-04-20       |
| [v3.15](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v3.15/docs/README.md)   | 2024-04-18       |
| [v3.14](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v3.14/docs/README.md)   | 2024-03-18       |
| [v3.13](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v3.13/docs/README.md)   | 2024-03-01       |
| [v3.12](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v3.12/docs/README.md)   | 2024-02-21       |
| [v3.11](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v3.11/docs/README.md)   | 2024-02-07       |
| [v3.10](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v3.10/docs/README.md)   | 2024-01-28       |
| [v3.9](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v3.9/docs/README.md)     | 2024-01-06       |
| [v3.8](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v3.8/docs/README.md)     | 2023-12-14       |
| [v3.7](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v3.7/docs/README.md)     | 2023-11-22       |
| [v3.6](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v3.6/docs/README.md)     | 2023-11-11       |
| [v3.5](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v3.5/docs/README.md)     | 2023-11-04       |
| [v3.4](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v3.4/docs/README.md)     | 2023-10-14       |
| [v3.3](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v3.3/docs/README.md)     | 2023-09-27       |
| [v3.2](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v3.2/docs/README.md)     | 2023-09-01       |
| [v3.1](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v3.1/docs/README.md)     | 2023-08-16       |
| [v3.0](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v3.0/docs/README.md)     | 2023-08-09       |
| [v2.19](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v2.19/deploy/README.md) | 2023-07-20       |
| [v1.3](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v1.3/deploy/README.md)   | 2021-07-14       |
| [v0.17](https://github.com/SumoLogic/sumologic-kubernetes-collection/tree/release-v0.17/deploy/README.md) | 2020-11-21       |

## Roadmap

Please refer to [roadmap](ROADMAP.md) document.

## License

This project is released under the [Apache 2.0 License](./LICENSE).

## Contributing

Please refer to our [Contributing](./CONTRIBUTING.md) documentation to get started.

## Code Of Conduct

Please refer to our [Code of Conduct](CODE_OF_CONDUCT.md).
