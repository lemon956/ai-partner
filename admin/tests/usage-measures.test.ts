import assert from 'node:assert/strict';
import test from 'node:test';
import type {UsageCall} from '../../shared/usage.ts';
import {callStatus,usageMeasures} from '../src/usage-measures.ts';

function measures(units:Record<string,number>){
 return usageMeasures({units,duration_ms:8321,input_tokens:null,output_tokens:null,cached_tokens:null} as UsageCall);
}

test('请求耗时不能当成语音时长，文件估算独立标记',()=>{
 assert.deepEqual(measures({requests:1}),['请求 1 次']);
 assert.deepEqual(measures({audio_input_seconds:1.25,provider_audio_seconds:2}),['音频输入 1.25 秒','识别服务返回时长 2 秒']);
 assert.deepEqual(measures({generated_audio_seconds:3.5,duration_from_file:1}),['按文件时长估算 3.5 秒']);
 assert.equal(callStatus.submitted,'等待结果');
});

test('展示实际输入输出尺寸并区分请求参数与视频实测数据',()=>{
 assert.deepEqual(measures({input_images:1,input_image_1_width:512,input_image_1_height:512,images:1,image_1_width:1536,image_1_height:1024}),[
  '输入图片 1 张 · 512×512','输出图片 1 张 · 1536×1024'
 ]);
 assert.deepEqual(measures({requested_video_seconds:6,video_width:1280,video_height:720,video_fps:24,video_seconds:5.8,video_has_audio:0}),[
  '请求视频参数 6 秒','输出视频 1280×720 · 24 fps · 5.8 秒 · 无音轨'
 ]);
});
