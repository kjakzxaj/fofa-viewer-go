export namespace config {
	
	export class Settings {
	    email: string;
	    key: string;
	    api: string;
	    maxSize: number;
	    checkStatus: boolean;
	    proxyStatus: boolean;
	    proxyType: string;
	    proxyIp: string;
	    proxyPort: string;
	    proxyUser: string;
	    proxyPassword: string;
	
	    static createFrom(source: any = {}) {
	        return new Settings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.email = source["email"];
	        this.key = source["key"];
	        this.api = source["api"];
	        this.maxSize = source["maxSize"];
	        this.checkStatus = source["checkStatus"];
	        this.proxyStatus = source["proxyStatus"];
	        this.proxyType = source["proxyType"];
	        this.proxyIp = source["proxyIp"];
	        this.proxyPort = source["proxyPort"];
	        this.proxyUser = source["proxyUser"];
	        this.proxyPassword = source["proxyPassword"];
	    }
	}

}

export namespace data {
	
	export class Row {
	    num: number;
	    host: string;
	    title: string;
	    ip: string;
	    domain: string;
	    port: number;
	    protocol: string;
	    server: string;
	    os: string;
	    icp: string;
	    product: string;
	    fid: string;
	    certCN: string;
	    certOrg: string;
	    lastUpdateTime: string;
	
	    static createFrom(source: any = {}) {
	        return new Row(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.num = source["num"];
	        this.host = source["host"];
	        this.title = source["title"];
	        this.ip = source["ip"];
	        this.domain = source["domain"];
	        this.port = source["port"];
	        this.protocol = source["protocol"];
	        this.server = source["server"];
	        this.os = source["os"];
	        this.icp = source["icp"];
	        this.product = source["product"];
	        this.fid = source["fid"];
	        this.certCN = source["certCN"];
	        this.certOrg = source["certOrg"];
	        this.lastUpdateTime = source["lastUpdateTime"];
	    }
	}

}

export namespace main {
	
	export class ExportRequest {
	    tabId: string;
	    outputPath: string;
	    directory: string;
	    maxPages: number;
	    full: boolean;
	    fields: string[];
	
	    static createFrom(source: any = {}) {
	        return new ExportRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.tabId = source["tabId"];
	        this.outputPath = source["outputPath"];
	        this.directory = source["directory"];
	        this.maxPages = source["maxPages"];
	        this.full = source["full"];
	        this.fields = source["fields"];
	    }
	}
	export class HintItem {
	    label: string;
	    value: string;
	
	    static createFrom(source: any = {}) {
	        return new HintItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.label = source["label"];
	        this.value = source["value"];
	    }
	}
	export class RootDomainCollectRequest {
	    domainsText: string;
	    customQuery: string;
	    excludeHoneypot: boolean;
	    full: boolean;
	    fields: string[];
	    deepExpand: boolean;
	    scope: string;
	    capAt10k: boolean;
	    useFofa: boolean;
	    useQuake: boolean;
	
	    static createFrom(source: any = {}) {
	        return new RootDomainCollectRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.domainsText = source["domainsText"];
	        this.customQuery = source["customQuery"];
	        this.excludeHoneypot = source["excludeHoneypot"];
	        this.full = source["full"];
	        this.fields = source["fields"];
	        this.deepExpand = source["deepExpand"];
	        this.scope = source["scope"];
	        this.capAt10k = source["capAt10k"];
	        this.useFofa = source["useFofa"];
	        this.useQuake = source["useQuake"];
	    }
	}
	export class UnifiedCollectPreview {
	    domains: string[];
	    fofa: string;
	    quake: string;
	    scope: string;
	
	    static createFrom(source: any = {}) {
	        return new UnifiedCollectPreview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.domains = source["domains"];
	        this.fofa = source["fofa"];
	        this.quake = source["quake"];
	        this.scope = source["scope"];
	    }
	}
	export class SearchRequest {
	    query: string;
	    excludeHoneypot: boolean;
	    full: boolean;
	    fields: string[];
	
	    static createFrom(source: any = {}) {
	        return new SearchRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.query = source["query"];
	        this.excludeHoneypot = source["excludeHoneypot"];
	        this.full = source["full"];
	        this.fields = source["fields"];
	    }
	}
	export class TabState {
	    id: string;
	    title: string;
	    query: string;
	    rows: data.Row[];
	    total: number;
	    loaded: number;
	    next: string;
	    page: number;
	    hasMore: boolean;
	    loading: boolean;
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new TabState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.query = source["query"];
	        this.rows = this.convertValues(source["rows"], data.Row);
	        this.total = source["total"];
	        this.loaded = source["loaded"];
	        this.next = source["next"];
	        this.page = source["page"];
	        this.hasMore = source["hasMore"];
	        this.loading = source["loading"];
	        this.error = source["error"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

