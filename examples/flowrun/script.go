package main

// runJS wires the buttons to the editor's runner and shows its state and result; plugin.Once renders it once
// per page with the page's nonce. The runner's back channel (stop, step, resume) needs no script: it is the
// option controlUrl in the editor's JSON (flowit.RunnerSSE).
const runJS = `	var el = document.getElementById("flow");
	var run = document.getElementById("run-run");
	var step = document.getElementById("run-step");
	var stop = document.getElementById("run-stop");
	var state = document.getElementById("run-state");
	var result = document.getElementById("run-result");
	if (!el || !run || !step || !stop) return;
	var badge = { idle: "bg-secondary-lt", running: "bg-blue-lt", paused: "bg-yellow-lt" };
	function show(s) {
		state.textContent = s;
		state.className = "badge " + (badge[s] || "bg-secondary-lt");
		stop.disabled = s === "idle";
		run.disabled = s === "running";
	}
	el.addEventListener("flowit:runstatechange", function (e) { show(e.detail.state); });
	el.addEventListener("flowit:runmessage", function (e) {
		var m = e.detail;
		if (m.type === "run.start") { result.textContent = ""; result.className = "text-secondary"; }
		if (m.type === "node.output" && m.handle === "result" && !m.path) result.textContent = "Result: " + m.value;
		if (m.type === "run.error") { result.textContent = "Run ended: " + m.message; result.className = "text-danger"; }
	});
	function quiet(p) { if (p && p.catch) p.catch(function () {}); }
	run.addEventListener("click", function () { quiet(el.run()); });
	step.addEventListener("click", function () { quiet(el.step()); });
	stop.addEventListener("click", function () { el.stop(); });
`
