<script>
  import { onMount } from "svelte";
  import { writable } from "svelte/store";

  

  let ws;
  //let messages = [];
  export const messages = writable([]);
  let input = "";
  let name = "";
  let connected = false;

  function connect() {
    
    ws = new WebSocket("ws://localhost:8080/bc");
    

    ws.onopen = () => {
      connected = true;
      console.log(ws.readyState);
      //messages.push("Connected!");
      // @ts-ignore
      window.ws = ws;// debug mode 
    };

    // ws.onmessage = (event) => {
    //   messages.push(event.data);
    //   console.log(messages)
    // };

    ws.onmessage = (event) => {
      messages.update(msgs => [...msgs, event.data]);
      console.log("Received:", event.data);
    };

    ws.onclose = () => {
      connected = false;
      console.log("Disconnected.");
    };
  }

  function setName() {
    if (ws && name.trim() !== "") {
      ws.send(JSON.stringify({ type: "setName", name }));
    }
  }

  function sendMessage() {
    if (ws && input.trim() !== "") {
      ws.send(JSON.stringify({ type: "message", text: input }));
      input = "";
    }
  }

  onMount(connect);
</script>

<main>
  <h1>💬 Simple Chat</h1>

  {#if !connected}
    <p>Connecting...</p>
  {/if}

  <div>
    <input
      placeholder="Your name"
      bind:value={name}
    />
    <button on:click={setName}>Set Name</button>
  </div>

  <div style="border:1px solid #ccc; padding:8px; height:200px; overflow-y:auto; margin:8px 0;">
    {#each $messages as msg}
      <div>{msg}</div>
    {/each}
  </div>

  <div>
    <input
      placeholder="Type message..."
      bind:value={input}
      on:keydown={(e) => e.key === "Enter" && sendMessage()}
    />
    <button on:click={sendMessage}>Send</button>
  </div>
</main>

<style>
  main {
    max-width: 400px;
    margin: auto;
    font-family: sans-serif;
  }
  input {
    padding: 4px;
  }
  button {
    margin-left: 4px;
  }
</style>
