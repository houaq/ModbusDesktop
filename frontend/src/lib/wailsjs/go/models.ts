export namespace main {
	
	export class taskRuntimeState {
	    connectionState: string;
	    lastResult: string;
	    lastSuccessTime: string;
	    lastRttMs: number;
	    requestCount: number;
	    successCount: number;
	    errorCount: number;
	    timeoutCount: number;
	
	    static createFrom(source: any = {}) {
	        return new taskRuntimeState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.connectionState = source["connectionState"];
	        this.lastResult = source["lastResult"];
	        this.lastSuccessTime = source["lastSuccessTime"];
	        this.lastRttMs = source["lastRttMs"];
	        this.requestCount = source["requestCount"];
	        this.successCount = source["successCount"];
	        this.errorCount = source["errorCount"];
	        this.timeoutCount = source["timeoutCount"];
	    }
	}
	export class ActionResponse {
	    ok: boolean;
	    message: string;
	    state: taskRuntimeState;
	
	    static createFrom(source: any = {}) {
	        return new ActionResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.message = source["message"];
	        this.state = this.convertValues(source["state"], taskRuntimeState);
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
	export class RTUConnectRequest {
	    port: string;
	    baudRate: number;
	    dataBits: number;
	    parity: string;
	    stopBits: number;
	    unitId: number;
	    timeoutMs: number;
	
	    static createFrom(source: any = {}) {
	        return new RTUConnectRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.port = source["port"];
	        this.baudRate = source["baudRate"];
	        this.dataBits = source["dataBits"];
	        this.parity = source["parity"];
	        this.stopBits = source["stopBits"];
	        this.unitId = source["unitId"];
	        this.timeoutMs = source["timeoutMs"];
	    }
	}
	export class ReadBitsResponse {
	    ok: boolean;
	    error: string;
	    txHex: string;
	    rxHex: string;
	    values: boolean[];
	    rttMs: number;
	    state: taskRuntimeState;
	
	    static createFrom(source: any = {}) {
	        return new ReadBitsResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.error = source["error"];
	        this.txHex = source["txHex"];
	        this.rxHex = source["rxHex"];
	        this.values = source["values"];
	        this.rttMs = source["rttMs"];
	        this.state = this.convertValues(source["state"], taskRuntimeState);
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
	export class ReadHoldingRequest {
	    startAddress: number;
	    quantity: number;
	
	    static createFrom(source: any = {}) {
	        return new ReadHoldingRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.startAddress = source["startAddress"];
	        this.quantity = source["quantity"];
	    }
	}
	export class ReadHoldingResponse {
	    ok: boolean;
	    error: string;
	    txHex: string;
	    rxHex: string;
	    values: number[];
	    rttMs: number;
	    state: taskRuntimeState;
	
	    static createFrom(source: any = {}) {
	        return new ReadHoldingResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.error = source["error"];
	        this.txHex = source["txHex"];
	        this.rxHex = source["rxHex"];
	        this.values = source["values"];
	        this.rttMs = source["rttMs"];
	        this.state = this.convertValues(source["state"], taskRuntimeState);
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
	export class TCPConnectRequest {
	    host: string;
	    port: number;
	    unitId: number;
	    timeoutMs: number;
	
	    static createFrom(source: any = {}) {
	        return new TCPConnectRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.host = source["host"];
	        this.port = source["port"];
	        this.unitId = source["unitId"];
	        this.timeoutMs = source["timeoutMs"];
	    }
	}
	export class WriteMultipleCoilsRequest {
	    startAddress: number;
	    values: boolean[];
	
	    static createFrom(source: any = {}) {
	        return new WriteMultipleCoilsRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.startAddress = source["startAddress"];
	        this.values = source["values"];
	    }
	}
	export class WriteMultipleRegistersRequest {
	    startAddress: number;
	    values: number[];
	
	    static createFrom(source: any = {}) {
	        return new WriteMultipleRegistersRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.startAddress = source["startAddress"];
	        this.values = source["values"];
	    }
	}
	export class WriteResponse {
	    ok: boolean;
	    error: string;
	    txHex: string;
	    rxHex: string;
	    rttMs: number;
	    state: taskRuntimeState;
	
	    static createFrom(source: any = {}) {
	        return new WriteResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.error = source["error"];
	        this.txHex = source["txHex"];
	        this.rxHex = source["rxHex"];
	        this.rttMs = source["rttMs"];
	        this.state = this.convertValues(source["state"], taskRuntimeState);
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
	export class WriteSingleCoilRequest {
	    address: number;
	    value: boolean;
	
	    static createFrom(source: any = {}) {
	        return new WriteSingleCoilRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.address = source["address"];
	        this.value = source["value"];
	    }
	}
	export class WriteSingleRegisterRequest {
	    address: number;
	    value: string;
	
	    static createFrom(source: any = {}) {
	        return new WriteSingleRegisterRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.address = source["address"];
	        this.value = source["value"];
	    }
	}

}

