import type {EndpointAuth,ModelEndpoint} from './contracts.ts';

// 从不同认证方式的配置里提取所需密钥引用，供端点编辑和缺项提示复用。
export function modelCredentialReferences(endpoint:Pick<ModelEndpoint,'auth'|'api_key_env'|'billing'>):string[]{
 const billing=endpoint.billing;
 return [...new Set([...inferenceReferences(endpoint),billing?.access_ref,billing?.key_ref].filter((v):v is string=>!!v))];
}
function inferenceReferences(endpoint:Pick<ModelEndpoint,'auth'|'api_key_env'>):string[]{
 const auth=endpoint.auth;
 if(!auth)return endpoint.api_key_env?[endpoint.api_key_env]:[];
 if(auth.type==='none')return [];
 const refs=[auth.secret_ref];
 if(auth.type==='oauth2_client_credentials')refs.push(auth.client_id_ref);
 if(auth.type==='aws_sigv4')refs.push(auth.access_key_ref,auth.session_token_ref);
 if(auth.type==='hmac')refs.push(auth.access_key_ref);
 return [...new Set(refs.filter((v):v is string=>!!v))];
}

export const modelAuthNames:Record<EndpointAuth['type'],string>={none:'无需鉴权',bearer:'Authorization: Bearer',header_api_key:'指定 Header 的 API Key',query_api_key:'查询参数 API Key',body_api_key:'JSON 正文 API Key',oauth2_client_credentials:'OAuth2 客户端凭据（自动刷新）',aws_sigv4:'AWS Signature V4',hmac:'HMAC 签名（可配置模板）'};

// 切换认证类型时保留可复用的密钥引用，同时重置与原鉴权方式有关的前缀等参数。
export function selectModelAuth(endpoint:Pick<ModelEndpoint,'auth'|'api_key_env'>,type:EndpointAuth['type']):EndpointAuth {
 const previous=endpoint.auth;
 if(previous?.type===type)return {...previous};
 return {...previous,type,secret_ref:previous?.secret_ref||endpoint.api_key_env,prefix:undefined,
  header:type==='header_api_key'?'X-Api-Key':type==='oauth2_client_credentials'?'Authorization':type==='hmac'?'X-Signature':undefined,
  name:type==='query_api_key'?'api_key':type==='body_api_key'?'/api_key':undefined};
}
