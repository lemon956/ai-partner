// 生成、编辑、审核使用同一份结构化生平，档案本身和应用该档案的机器人分别保存。
export type BiographyContent={name:string;gender:string;age:number;occupation:string;hometown:string;residence:string;background:string;education:string;traits:string[];values:string[];interests:string[];habits:string[];speaking_style:string;goals:string[];relationships:{name:string;role:string;description:string}[];milestones:{period:string;event:string;impact:string}[]};
export type CompanionBiography={id:string;title:string;content:BiographyContent;reviewed:boolean;created_at:string;updated_at:string};
export type BiographyLibrary={profiles:CompanionBiography[];active_id:string};
export function blankBiography():BiographyContent{return {name:'',gender:'',age:0,occupation:'',hometown:'',residence:'',background:'',education:'',traits:[],values:[],interests:[],habits:[],speaking_style:'',goals:[],relationships:[],milestones:[]};}
