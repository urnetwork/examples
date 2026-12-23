import {URNetwork} from "urnetwork";
import {openDevice as openIntegratedDevice} from "../integration/client.mjs";
export function openDevice(config, wasmOptions = {}) {return openIntegratedDevice(URNetwork, config, wasmOptions);}
