import hashlib
import json
import os
from pathlib import Path
import tarfile


def sha256(data):
    return 'sha256:' + hashlib.sha256(data).hexdigest()


folder = Path(os.environ['RUNNER_TEMP']) / 'sample-package'
archive_path = folder / 'image.oci.tar'
revision = os.environ['GITHUB_SHA']
with tarfile.open(archive_path) as archive:
    manifest, = json.load(archive.extractfile('index.json'))['manifests']
    image_digest = manifest['digest']

    def verified_blob(digest):
        data = archive.extractfile('blobs/' + digest.replace(':', '/', 1)).read()
        if sha256(data) != digest:
            raise ValueError('OCI 对象摘要不符')
        return data

    contents = json.loads(verified_blob(image_digest))
    config = json.loads(verified_blob(contents['config']['digest']))
    if config['config']['Labels']['org.opencontainers.image.revision'] != revision:
        raise ValueError('镜像提交与本次合并提交不符')
    if (config['os'], config['architecture']) != ('linux', 'amd64'):
        raise ValueError('OCI 平台与本次合并构建不符')
    for layer in contents['layers']:
        verified_blob(layer['digest'])

receipt = {
    'project': os.environ['GITHUB_REPOSITORY'],
    'commit': revision,
    'pr': int(os.environ['SAMPLE_PR']),
    'run': int(os.environ['GITHUB_RUN_ID']),
    'attempt': int(os.environ['GITHUB_RUN_ATTEMPT']),
    'channel': 'backend',
    'platform': 'linux/amd64',
    'archive': archive_path.name,
    'size': archive_path.stat().st_size,
    'imageDigest': image_digest,
    'archiveDigest': sha256(archive_path.read_bytes()),
    'artifactId': int(os.environ['SAMPLE_ARTIFACT_ID']),
    'artifactDigest': 'sha256:' + os.environ['SAMPLE_ARTIFACT_DIGEST'].removeprefix('sha256:'),
}
(folder / 'build.json').write_text(json.dumps(receipt, indent=2) + '\n')
