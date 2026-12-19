# Render pipeline

## Data Shapes

- [[29c147f317ed]]
- [[e59fe2e0fdd8]]
- [[65c4d5be08c7]]

## Steps

### Data Flow

- [[1a4aaadc2e5b]]
- [[9526c2a4118b]]
- [[2eb5e8b20297]]
- [[61cf8768d4d5]]

### Subcommand Design

- [[97eda41064df]]
- [[a1cb44e7a1ff]]
- [[b1d23acf652e]]
- [[7b7ae81257e3]]

### [[7d1150c19724]] → renderers (the parsed graph)

- [[ca0fe5b1a85f]]
- [[d2a2c18f7eec]]
- [[915ba11db4f3]]
- [[7ffd1446a6bb]]
- [[976ab355cdf0]]
- [[698c46cd24eb]]
- [[517972f87381]]
- [[48766642b5a3]]
- [[0936f7341419]]

### Renderers → stdout (format envelope)

- [[b4b4eba6b551]]: one document, project first, then modules. — [[41c5eed6ad31]], [[3f5cc1520375]]
- [[45331bdc0bd0]]: one digraph, with identity-hash ids, name labels and its edge kinds. — [[3b3e5a3ac62c]], [[517972f87381]], [[6d6e66adec69]], [[00cb80365ac6]]

#### [[172d16ca0eac]]

- nodes: node fields — [[ddcc4d058735]]
- edges: edge list — [[80b24fbec5f3]]
- under `--slim`: slim output, nodes only, slim node fields — [[7307ef8ca5a3]], [[9a4e4977d9bb]], [[fd864900178d]]

### Shape contract

- [[2f750f14f5f5]]
- [[4f7eebe876c9]]
- [[fbecc770148c]]
- [[ea1556146503]]
- [[e4419d6caee9]]
- [[55b426380b2c]]
- [[ec65dd320f8a]]
- [[fabb7c9ef12a]]
- [[6e655328e624]]
