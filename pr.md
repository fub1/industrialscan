Role: Expert Golang Network Developer
Task: Create a high-performance, multi-threaded ARP Scanner CLI tool for Windows x64.

Context:
We need to detect devices on specific network segments via ARP. Since a /8 network is too large, the tool must scan smaller chunks (e.g., a /16 block) at a time. The tool ignores the local interface's subnet mask and forces ARP requests to the user-specified range.

Requirements:

1.  **Platform & Library**:
    * Target: Windows x64.
    * Library: `github.com/google/gopacket`.
    * Must handle Windows interface names (GUIDs) correctly.

2.  **Input Flags**:
    * `-net`: The target network IP (String). Default: "192.168.0.0".
    * `-mask`: The subnet mask bits (Int). Default: 16.
    * `-iface`: (Optional) Name or index of the network interface to use. If not provided, list available interfaces and prompt user to select one interactively.
    * `-workers`: Number of concurrent threads. Default: 500.

3.  **Core Logic**:
    * **IP Generation**: Based on the provided `-net` and `-mask`, calculate the range of IPs to scan. (e.g., if input is 192.168.0.0/16, iterate from 192.168.0.0 to 192.168.255.255).
    * **Worker Pool**: Implement a worker pool pattern to handle the scanning concurrency. Do not spawn a goroutine for every IP; use a fixed number of workers consuming from a job channel.
    * **Packet Construction**: Send ARP Requests.
        * Source MAC/IP: From the selected local interface.
        * Dst MAC: Broadcast (ff:ff:ff:ff:ff:ff).
        * Dst IP: The calculated target IP from the range.

4.  **Output**:
    * Print "[FOUND] IP Address - MAC Address" immediately when a reply is received.
    * Show a progress bar or percentage indicator (optional but recommended).

5.  **Constraints**:
    * Code must be a single `main.go` file.
    * Must be robust against Windows socket errors (e.g., add a tiny sleep if necessary to avoid buffer overflow).

Please provide the complete `main.go` code and the command to compile it for Windows.