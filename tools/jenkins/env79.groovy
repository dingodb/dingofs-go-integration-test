if(params.TARGET == 'env79') {
  if(params.ACTION=='RUN') {
    def who = currentBuild.getBuildCauses('hudson.model.Cause$UserIdCause')
    if(who.size()!=1 || who[0].userId!='dingofs') error('真实注入需由授权用户手动发起')
  }
  node('dingofs_10.220.88.30') {
    withEnv(['PATH+GO=/home/dingofs/.local/dingofs-cicd/go/bin:/home/dingofs/miniforge3/bin',
             'ENV79_PIPELINE_VERSION=@PIPELINE_VERSION@',
             'LAUNCHER_SHA=@LAUNCHER_SHA@','GOMAXPROCS=6',
             'CI_ROOT=/mnt/disk1/sunx-ai/.env79-ci']) {
      dir("build-${env.BUILD_NUMBER}") {
        currentBuild.displayName="#${env.BUILD_NUMBER} ${params.ACTION} env79 ${params.SUITE}"
        def bootstrap = '''#!/bin/bash
set -euo pipefail
umask 077
launcher="$CI_ROOT/launchers/$LAUNCHER_SHA.py"
test "$(sha256sum "$launcher" | cut -d' ' -f1)" = "$LAUNCHER_SHA"
export ENV79_WORKSPACE="$PWD"
exec python3 -IBu "$launcher" '''
        boolean prepared = false
        try {
          stage('锁定源码并构建') {
            sh 'umask 077; mkdir evidence'
            sh(bootstrap+'prepare')
            prepared = true
            sh 'ln -s "$CI_ROOT/builds/build-$BUILD_NUMBER/go/output" output'
          }
          stage('env79 专项') {
            lock(resource:'cluster-10.220.70.79') {
              int rc=sh(returnStatus:true,script:bootstrap+'execute')
              if(rc==10) unstable('已选范围有受限条目，详见 results.csv')
              else if(rc!=0) error('故障专项未全部通过，请核查 results.csv 和清理记录')
            }
          }
        } finally {
          if(prepared) {
            try {
              if(params.ACTION=='RUN') sh(bootstrap+'finalize')
            } finally {
              sh '''#!/bin/bash
set -euo pipefail
umask 077
report="$CI_ROOT/builds/build-$BUILD_NUMBER/go/evidence"
test ! -L "$report"
test -z "$(find "$report" ! -type d ! -type f -print -quit)"
cp -R "$report/." evidence/
'''
              archiveArtifacts artifacts:'evidence/**'
            }
          }
        }
      }
    }
  }
  return
}
if(params.TARGET!='40-dingofs' || params.ACTION=='PRECHECK' || params.CASE_ID?.trim() || params.SUITE!='all' || params.RUN_LEVEL!='all') error('40-dingofs 仅支持默认单例的 PLAN / RUN')
