# Validation pipeline

## Data Shapes

- [[c3298bcfc499]]

## Steps

### Data Flow

- [[97c3062ccee8]]
- [[c70410fa89f2]]
- [[04b4b33cd579]]
- the project schema, the module schema and the units schemas, composed from the resolved profile. — [[d9aae697d006]], [[3c841328b785]], [[d0fb649f7081]], [[eab68b3395d6]]
- content path existence, no content file opened, missing files reported. — [[c79c1e35dc81]], [[fd15a1978a30]], [[56c8f948feca]]
- identity-hash uniqueness, cross-reference targets, mandatory preq_id, priority presence. — [[c38ceb532347]], [[38ddb11da0b9]], [[dd652f4da6b3]], [[1fe2cf015392]]
- one graph per checked reference kind, the fixed requires_module edge, no edge list of its own, acyclicity. — [[39cdcffc8304]], [[cc9c70b6fcd6]], [[d6bebb8c84fd]], [[c53bf22f7cf7]]
- module name agreement. — [[a4824399d857]]
- uncovered components. — [[55303dd58879]]
- underived project requirements, unimplemented module requirements, pending derivation as a note. — [[d58087cd9f32]], [[43152aefbd14]], [[beb6d73c7292]]
- the section envelope, coupled content against its module's schema. — [[928f015aa110]], [[cf2c1970efef]]
- modules with a units file, the project's units, format v1. — [[a8da83cee407]], [[1d0cd8330b55]], [[68172daae820]]
- the entries and the notes in, sorted by path, one report on stdout. — [[696150e9053f]], [[63808a7745eb]], [[68da13bc7aef]], [[6a7114b771b0]]

### Execution Order

- [[97c3062ccee8]]
- [[5417dc12743b]]
- [[792db82c89d8]]
- [[51affad90305]]
- [[9b2c1b16cce9]]
- [[68da13bc7aef]]
- [[89f4f4374061]]
- [[935847d107cf]]
- [[9390a20e8173]]

### Error Accumulation

- [[fc1c60178c22]]
- [[66646c2a0ec5]]
- Notes beside the entries, from requirement_coverage and format; a note is no entry, counted by nothing, moving no exit code. — [[c59969802dcb]], [[beb6d73c7292]], [[6296981043f0]], [[c687f2b0bb7b]], [[7158e2af0a01]], [[e2392b28cdf8]], [[a59d4dd72bbe]]

### Checker input (the spec directory path)

- [[59b341eb2a31]]
- [[108c0a0479b3]]

### Checker output (appended to shared list)

- A validation entry, five fields: — [[c3a32d9b6ec6]]
- check: the producing check — [[c70410fa89f2]]
- severity: always error — [[92be33a52c7b]]
- path: file or file and pointer, the schema entry's pointer — [[ee2f7181d46d]], [[44e2200c671c]]
- message: human-readable — [[018a99798c5d]]
- schema_path: the violated schema path, set by two checks, empty elsewhere — [[ecb1202a7343]], [[de8089be4008]]
- [[1b325eb47c79]]
- [[2ef759a0c93b]]

### Report on stdout

- [[b71c7fcc9a94]]
- valid: no entries; notes aside — [[936e3c36e968]], [[a59d4dd72bbe]]
- error_count: every entry; notes uncounted — [[499ebf5de102]], [[e2392b28cdf8]]
- warning_count: always 0; no warnings — [[c45a00d33c24]], [[66387924b93e]]
- errors: sorted by path — [[68da13bc7aef]]
- notes: omitted when empty; the note's keys — [[601b7b6b59dd]], [[482eeb3eeba8]]
- [[923713ce4372]]
- Exit code: 0 when valid, read off the report, notes alone; shape changes. — [[a26393fc7da6]], [[d6a53f1362a4]], [[a59d4dd72bbe]], [[a24ce6192d82]]
