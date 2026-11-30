import hashlib
import pathlib
import stat
import tomllib


def require(condition, message):
    if not condition:
        raise ValueError(message)


def catalog_shape(document):
    if 'catalog' not in document:
        return 'absent', None, None
    envelope = document['catalog']
    require(type(envelope) is dict and set(envelope) == {'schema_version', 'snapshot'},
            'malformed catalog envelope: expected exactly schema_version and snapshot')
    version = envelope['schema_version']
    require(type(version) is int and version == 2, 'malformed or unsupported catalog schema; expected integer 2')
    snapshot = envelope['snapshot']
    require(type(snapshot) is dict and set(snapshot) == {'instances'},
            'malformed catalog.snapshot: expected exactly instances')
    instances = snapshot['instances']
    require(type(instances) is list, 'malformed catalog.snapshot.instances: expected array')
    require(all(type(entry) is dict for entry in instances),
            'malformed catalog.snapshot.instances: expected instance tables')
    return 'schema_2', version, len(instances)


def require_empty_catalog(document):
    shape, version, count = catalog_shape(document)
    require(count in (None, 0), f'catalog.snapshot.instances contains {count} record(s); expected none')
    return {'catalog_state': shape, 'schema_version': version, 'instance_count_on_disk': count,
            'effective_instance_count': 0}


def inspect_disposable(data, library, cache):
    require(data.resolve(strict=True) == data and data.is_dir(), 'noncanonical disposable data root')
    block = data / 'block.toml'
    glob = data / 'block-global.toml'
    require(all(stat.S_ISREG(p.lstat().st_mode) and p.resolve(strict=True) == p for p in (block, glob)),
            'config is not a regular file directly inside the disposable root')
    raw = block.read_bytes()
    cfg, prefs_doc = tomllib.loads(raw.decode('utf-8')), tomllib.loads(glob.read_text(encoding='utf-8'))
    require(set(cfg) <= {'storage', 'catalog'}, 'unexpected config sections: refuse to export raw fixture')
    storage = cfg.get('storage')
    require(type(storage) is dict and set(storage) == {'library', 'cache'}, 'unexpected storage shape')
    require(storage['library'] == str(library) and storage['cache'] == str(cache), 'unexpected configured storage roots')
    require(library != cache and all(p.parent == data and p.is_dir() and p.resolve(strict=True) == p
                                      for p in (library, cache)), 'unvalidated disposable storage roots')
    receipt = require_empty_catalog(cfg)
    prefs = prefs_doc.get('preferences')
    require(type(prefs) is dict and prefs.get('onboarding_complete') is False, 'unexpected onboarding state')
    recent = prefs.get('recent_minecraft_versions', [])
    accounts = prefs_doc.get('accounts', [])
    require(recent == [] and accounts == [], 'unexpected recents or accounts')
    entries = len(list(library.iterdir()))
    require(entries == 0, 'unexpected entries in the separate disposable library')
    receipt.update(block_toml_sha256=hashlib.sha256(raw).hexdigest(), raw_block_toml=raw.decode('utf-8'),
                   library=str(library), cache=str(cache), library_entries=entries, recent_versions=recent,
                   recents_field_present='recent_minecraft_versions' in prefs, account_count=len(accounts))
    return receipt


if __name__ == '__main__':
    s = '[storage]\nlibrary = "/synthetic/games"\ncache = "/synthetic/cache"\n'
    v = '[catalog]\nschema_version = 2\n'
    empty = v + '[catalog.snapshot]\ninstances = []\n'
    nonempty = v + '[[catalog.snapshot.instances]]\nid = "qa-synthetic-row"\n'
    assert require_empty_catalog(tomllib.loads(s)) == {
        'catalog_state': 'absent', 'schema_version': None, 'instance_count_on_disk': None, 'effective_instance_count': 0}
    print('PASS absent catalog: no schema or persisted count; effective default count 0')
    assert require_empty_catalog(tomllib.loads(s + empty)) == {
        'catalog_state': 'schema_2', 'schema_version': 2, 'instance_count_on_disk': 0, 'effective_instance_count': 0}
    print('PASS explicit schema-2 empty catalog: persisted count 0')
    specimen = tomllib.loads(s + nonempty)
    assert not specimen.get('instances')  # The precise attempt-2 false negative.
    assert catalog_shape(specimen) == ('schema_2', 2, 1)
    try:
        require_empty_catalog(specimen)
    except ValueError as e:
        assert str(e) == 'catalog.snapshot.instances contains 1 record(s); expected none'
        print('PASS benign synthetic nested nonempty counterexample: historical top-level check misses it; revised check rejects count 1')
    else:
        raise AssertionError('nonempty nested counterexample did not fail')
    failures = {
        'catalog scalar': 'catalog = 2\n',
        'missing schema': '[catalog.snapshot]\ninstances = []\n',
        'unsupported schema': empty.replace(' = 2', ' = 1'),
        'wrong schema type': empty.replace(' = 2', ' = "2"'),
        'missing snapshot': v,
        'snapshot scalar': v + 'snapshot = false\n',
        'missing instances': v + '[catalog.snapshot]\n',
        'instances table': v + '[catalog.snapshot.instances]\n',
        'non-table record': empty.replace('[]', '[1]'),
        'unexpected snapshot field': empty + 'unknown = true\n',
    }
    for name, text in failures.items():
        try:
            require_empty_catalog(tomllib.loads(text))
        except ValueError as e:
            print('PASS rejected', name + ':', str(e))
        else:
            raise AssertionError('accepted '+name)
