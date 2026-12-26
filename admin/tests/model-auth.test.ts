import {test} from 'node:test';
import assert from 'node:assert/strict';
import {modelCredentialReferences,selectModelAuth} from '../../shared/model-auth.ts';
import type {EndpointAuth} from '../../shared/contracts.ts';

// 动态认证可能依赖多份密钥，测试需核对引用集合，不能只检查默认的接口密钥。
test('dynamic connections account for all referenced credentials without copying values',()=>{
 const base={api_key_env:'PARTNER_MODEL_OLD'};
 assert.deepEqual(modelCredentialReferences(base),['PARTNER_MODEL_OLD']);
 for(const [auth,want] of [
  [{type:'none',secret_ref:'PARTNER_MODEL_UNUSED'},[]],
  [{type:'oauth2_client_credentials',secret_ref:'PARTNER_MODEL_SECRET',client_id_ref:'PARTNER_MODEL_ID'},['PARTNER_MODEL_SECRET','PARTNER_MODEL_ID']],
  [{type:'aws_sigv4',secret_ref:'PARTNER_MODEL_SECRET',access_key_ref:'PARTNER_MODEL_ID',session_token_ref:'PARTNER_MODEL_SESSION'},['PARTNER_MODEL_SECRET','PARTNER_MODEL_ID','PARTNER_MODEL_SESSION']],
  [{type:'hmac',secret_ref:'PARTNER_MODEL_SECRET',access_key_ref:'PARTNER_MODEL_SECRET'},['PARTNER_MODEL_SECRET']],
 ] as [EndpointAuth,string[]][]){assert.deepEqual(modelCredentialReferences({...base,auth}),want);}
});

test('switching auth types does not send an OAuth token to an old API key header',()=>{
 const endpoint={api_key_env:'PARTNER_MODEL_SECRET',auth:{type:'header_api_key',header:'Old-Key',prefix:'Token ',secret_ref:'PARTNER_MODEL_SECRET'} as EndpointAuth};
 const oauth=selectModelAuth(endpoint,'oauth2_client_credentials');
 assert.equal(oauth.header,'Authorization');assert.equal(oauth.prefix,undefined);assert.equal(oauth.secret_ref,'PARTNER_MODEL_SECRET');
 assert.equal(selectModelAuth({...endpoint,auth:oauth},'header_api_key').header,'X-Api-Key');
 const edited={...oauth,header:'Custom-Authorization',token_url:'https://auth.example/token'};
 assert.deepEqual(selectModelAuth({...endpoint,auth:edited},edited.type),edited);
 assert.equal(selectModelAuth(endpoint,'body_api_key').name,'/api_key');
 assert.equal(selectModelAuth(endpoint,'query_api_key').name,'api_key');
});
