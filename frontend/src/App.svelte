<script>
    import { onMount } from "svelte";
    import {
        GetMemoryUsage,
        GetCPUUsage,
        GetMemoryDetails,
        GetCPUDetails,
    } from "../wailsjs/go/main/App";

    let memoryUsage = 0;
    let cpuUsage = 0;
    let memoryDetails = { total: 0, used: 0, free: 0, percent: 0 };
    let cpuDetails = [];
    let isLoading = true;
    let errorMessage = "";
    let darkMode = true;

    function toggleTheme() {
        darkMode = !darkMode;
        localStorage.setItem("theme", darkMode ? "dark" : "light");
        updateTheme();
    }

    function updateTheme() {
        if (darkMode) {
            document.body.classList.add("dark-theme");
        } else {
            document.body.classList.remove("dark-theme");
        }
    }

    function updateUsage() {
        isLoading = true;

        Promise.all([
            GetMemoryUsage().catch(() => 0),
            GetCPUUsage().catch(() => 0),
            GetMemoryDetails().catch(() => ({
                total: 0,
                used: 0,
                free: 0,
                percent: 0,
            })),
            GetCPUDetails().catch(() => []),
        ])
            .then(
                ([
                    memResult,
                    cpuResult,
                    memDetailsResult,
                    cpuDetailsResult,
                ]) => {
                    memoryUsage = memResult;
                    cpuUsage = cpuResult;
                    memoryDetails = memDetailsResult;
                    cpuDetails = cpuDetailsResult;
                    isLoading = false;
                    errorMessage = "";
                },
            )
            .catch((err) => {
                errorMessage = "Failed to fetch system data";
                isLoading = false;
            });
    }

    onMount(() => {
        updateUsage();
        const interval = setInterval(updateUsage, 2000);

        // Set theme based on user preference
        const savedTheme = localStorage.getItem("theme");
        if (savedTheme === "dark") {
            darkMode = true;
        } else if (savedTheme === "light") {
            darkMode = false;
        } else {
            const prefersDark = window.matchMedia(
                "(prefers-color-scheme: dark)",
            ).matches;
            darkMode = prefersDark;
        }

        updateTheme();

        return () => {
            clearInterval(interval);
        };
    });

    function formatNumber(num) {
        return num.toFixed(1);
    }
</script>

<svelte:head>
    <style>
        body {
            margin: 0;
            padding: 0;
            transition:
                background-color 0.3s ease,
                color 0.3s ease;
        }

        body.dark-theme {
            background-color: #121212;
            color: #e0e0e0;
        }
    </style>
</svelte:head>

<main class="container" class:dark-mode={darkMode}>
    <div class="card">
        <div class="header">
            <h1>System Monitor</h1>
            <button
                class="theme-toggle"
                on:click={toggleTheme}
                aria-label="Toggle theme"
            >
                {#if darkMode}
                    <!-- Sun icon -->
                    <svg
                        xmlns="http://www.w3.org/2000/svg"
                        width="20"
                        height="20"
                        viewBox="0 0 24 24"
                        fill="none"
                        stroke="currentColor"
                        stroke-width="2"
                        stroke-linecap="round"
                        stroke-linejoin="round"
                    >
                        <circle cx="12" cy="12" r="5"></circle>
                        <line x1="12" y1="1" x2="12" y2="3"></line>
                        <line x1="12" y1="21" x2="12" y2="23"></line>
                        <line x1="4.22" y1="4.22" x2="5.64" y2="5.64"></line>
                        <line x1="18.36" y1="18.36" x2="19.78" y2="19.78"
                        ></line>
                        <line x1="1" y1="12" x2="3" y2="12"></line>
                        <line x1="21" y1="12" x2="23" y2="12"></line>
                        <line x1="4.22" y1="19.78" x2="5.64" y2="18.36"></line>
                        <line x1="18.36" y1="5.64" x2="19.78" y2="4.22"></line>
                    </svg>
                {:else}
                    <!-- Moon icon -->
                    <svg
                        xmlns="http://www.w3.org/2000/svg"
                        width="20"
                        height="20"
                        viewBox="0 0 24 24"
                        fill="none"
                        stroke="currentColor"
                        stroke-width="2"
                        stroke-linecap="round"
                        stroke-linejoin="round"
                    >
                        <path
                            d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z"
                        ></path>
                    </svg>
                {/if}
            </button>
        </div>

        {#if errorMessage}
            <p class="error">{errorMessage}</p>
        {/if}

        <!-- CPU Section -->
        <div class="section">
            <h2>CPU Usage</h2>

            {#if isLoading && cpuUsage === 0}
                <div class="loading-container">
                    <div class="loading-spinner"></div>
                </div>
            {:else}
                <div class="result-container">
                    <div class="result">
                        <p class="result-label">Current usage:</p>
                        <p
                            class="number"
                            class:warning={cpuUsage > 60}
                            class:critical={cpuUsage > 80}
                        >
                            {formatNumber(cpuUsage)}%
                        </p>
                    </div>
                </div>

                {#if cpuDetails.length > 0}
                    <div class="cores-container">
                        <p class="subtitle">Individual Cores</p>
                        {#each cpuDetails as core, i}
                            <div class="progress-item">
                                <div class="progress-label">
                                    <span>Core {i}</span>
                                    <span class="value"
                                        >{formatNumber(core)}%</span
                                    >
                                </div>
                                <div class="progress-bar">
                                    <div
                                        class="progress-fill"
                                        class:warning={core > 60}
                                        class:critical={core > 80}
                                        style="width: {core}%"
                                    ></div>
                                </div>
                            </div>
                        {/each}
                    </div>
                {/if}
            {/if}
        </div>

        <!-- Memory Section -->
        <div class="section">
            <h2>Memory Usage</h2>

            {#if isLoading && memoryUsage === 0}
                <div class="loading-container">
                    <div class="loading-spinner"></div>
                </div>
            {:else}
                <div class="result-container">
                    <div class="result">
                        <p class="result-label">Current usage:</p>
                        <p
                            class="number"
                            class:warning={memoryUsage > 60}
                            class:critical={memoryUsage > 80}
                        >
                            {formatNumber(memoryUsage)}%
                        </p>
                    </div>
                </div>

                <div class="memory-details">
                    <div class="memory-item">
                        <span>Total</span>
                        <span class="value"
                            >{formatNumber(memoryDetails.total)} GB</span
                        >
                    </div>
                    <div class="memory-item">
                        <span>Used</span>
                        <span class="value"
                            >{formatNumber(memoryDetails.used)} GB</span
                        >
                    </div>
                    <div class="memory-item">
                        <span>Free</span>
                        <span class="value"
                            >{formatNumber(memoryDetails.free)} GB</span
                        >
                    </div>

                    <div class="progress-item memory-progress">
                        <div class="progress-bar">
                            <div
                                class="progress-fill"
                                class:warning={memoryUsage > 60}
                                class:critical={memoryUsage > 80}
                                style="width: {memoryUsage}%"
                            ></div>
                        </div>
                    </div>
                </div>
            {/if}
        </div>

        <button class="refresh-btn" on:click={updateUsage} disabled={isLoading}>
            {#if isLoading}
                Updating...
            {:else}
                Refresh Data
            {/if}
        </button>
    </div>
    <footer>Developed by Rajveer</footer>
</main>

<style>
    .container {
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: center;
        min-height: 100vh;
        background-color: #f5f7fa;
        font-family: "Segoe UI", Tahoma, Geneva, Verdana, sans-serif;
        padding: 20px;
        transition: background-color 0.3s ease;
    }

    .container.dark-mode {
        background-color: #121212;
    }

    .card {
        background-color: white;
        border-radius: 12px;
        box-shadow: 0 10px 30px rgba(0, 0, 0, 0.1);
        width: 90%;
        max-width: 500px;
        padding: 30px;
        transition:
            background-color 0.3s ease,
            box-shadow 0.3s ease;
    }

    .dark-mode .card {
        background-color: #1e1e1e;
        box-shadow: 0 10px 30px rgba(0, 0, 0, 0.3);
    }

    .header {
        display: flex;
        justify-content: space-between;
        align-items: center;
        margin-bottom: 30px;
    }

    h1 {
        color: #333;
        margin-top: 0;
        margin-bottom: 0;
        font-weight: 600;
        font-size: 28px;
        transition: color 0.3s ease;
    }

    .dark-mode h1 {
        color: #e0e0e0;
    }

    .theme-toggle {
        background: none;
        border: none;
        color: #555;
        width: 40px;
        height: 40px;
        border-radius: 50%;
        display: flex;
        align-items: center;
        justify-content: center;
        cursor: pointer;
        transition: background-color 0.3s ease;
        padding: 0;
        margin: 0;
    }

    .theme-toggle:hover {
        background-color: rgba(0, 0, 0, 0.05);
    }

    .dark-mode .theme-toggle {
        color: #e0e0e0;
    }

    .dark-mode .theme-toggle:hover {
        background-color: rgba(255, 255, 255, 0.1);
    }

    h2 {
        color: #444;
        font-size: 20px;
        margin-top: 0;
        margin-bottom: 20px;
        font-weight: 600;
        transition: color 0.3s ease;
    }

    .dark-mode h2 {
        color: #d0d0d0;
    }

    .section {
        margin-bottom: 30px;
        padding-bottom: 20px;
        border-bottom: 1px solid #eaeaea;
        transition: border-color 0.3s ease;
    }

    .dark-mode .section {
        border-bottom: 1px solid #333;
    }

    .section:last-of-type {
        border-bottom: none;
        margin-bottom: 20px;
    }

    .loading-container {
        display: flex;
        justify-content: center;
        align-items: center;
        height: 120px;
    }

    .loading-spinner {
        width: 40px;
        height: 40px;
        border: 4px solid rgba(67, 97, 238, 0.3);
        border-radius: 50%;
        border-top-color: #4361ee;
        animation: spin 1s ease-in-out infinite;
        transition: border-color 0.3s ease;
    }

    .dark-mode .loading-spinner {
        border: 4px solid rgba(115, 138, 255, 0.3);
        border-top-color: #738aff;
    }

    .result-container {
        display: flex;
        justify-content: center;
        align-items: center;
        margin-bottom: 20px;
    }

    .result {
        animation: fadeIn 0.5s ease;
        text-align: center;
    }

    .result-label {
        color: #555;
        font-size: 16px;
        margin-bottom: 5px;
        transition: color 0.3s ease;
    }

    .dark-mode .result-label {
        color: #b0b0b0;
    }

    .number {
        font-size: 64px;
        font-weight: 700;
        color: #4361ee;
        margin: 0;
        line-height: 1;
        transition: color 0.3s ease;
    }

    .dark-mode .number {
        color: #738aff;
    }

    .number.warning {
        color: #ff9800;
    }

    .number.critical {
        color: #f44336;
    }

    .subtitle {
        color: #666;
        font-size: 16px;
        margin-bottom: 15px;
        font-weight: 600;
        transition: color 0.3s ease;
    }

    .dark-mode .subtitle {
        color: #a0a0a0;
    }

    .cores-container {
        margin-top: 20px;
    }

    .progress-item {
        margin-bottom: 12px;
    }

    .progress-label {
        display: flex;
        justify-content: space-between;
        margin-bottom: 4px;
        font-size: 14px;
        color: #666;
        transition: color 0.3s ease;
    }

    .dark-mode .progress-label {
        color: #a0a0a0;
    }

    .progress-bar {
        height: 8px;
        background-color: #e0e0e0;
        border-radius: 4px;
        overflow: hidden;
        transition: background-color 0.3s ease;
    }

    .dark-mode .progress-bar {
        background-color: #333;
    }

    .progress-fill {
        height: 100%;
        background-color: #4361ee;
        border-radius: 4px;
        width: 0;
        transition:
            width 0.5s ease,
            background-color 0.3s ease;
    }

    .dark-mode .progress-fill {
        background-color: #738aff;
    }

    .progress-fill.warning {
        background-color: #ff9800;
    }

    .progress-fill.critical {
        background-color: #f44336;
    }

    .memory-details {
        margin-top: 20px;
    }

    .memory-item {
        display: flex;
        justify-content: space-between;
        margin-bottom: 8px;
        font-size: 14px;
        color: #666;
        transition: color 0.3s ease;
    }

    .dark-mode .memory-item {
        color: #a0a0a0;
    }

    .value {
        font-weight: 600;
        color: #333;
        transition: color 0.3s ease;
    }

    .dark-mode .value {
        color: #e0e0e0;
    }

    .memory-progress {
        margin-top: 15px;
    }

    .refresh-btn {
        width: 100%;
        padding: 14px;
        background-color: #4361ee;
        color: white;
        border: none;
        border-radius: 8px;
        cursor: pointer;
        font-size: 16px;
        font-weight: 600;
        transition: background-color 0.3s ease;
        margin-top: 10px;
    }

    .refresh-btn:hover {
        background-color: #3a56d4;
    }

    .refresh-btn:disabled {
        background-color: #a8b8ff;
        cursor: not-allowed;
    }

    .dark-mode .refresh-btn:disabled {
        background-color: #454f8c;
    }

    .error {
        color: #e63946;
        font-size: 14px;
        text-align: center;
        margin-bottom: 20px;
        padding: 10px;
        background-color: rgba(230, 57, 70, 0.1);
        border-radius: 8px;
        transition: background-color 0.3s ease;
    }

    .dark-mode .error {
        color: #ff6b6b;
        background-color: rgba(255, 107, 107, 0.1);
    }

    footer {
        margin-top: 20px;
        text-align: center;
        font-size: 0.9rem;
        color: rgba(0, 0, 0, 0.15);
        transition: color 0.3s ease;
    }

    .dark-mode footer {
        color: rgba(255, 255, 255, 0.1);
    }

    @keyframes spin {
        to {
            transform: rotate(360deg);
        }
    }

    @keyframes fadeIn {
        from {
            opacity: 0;
            transform: translateY(10px);
        }
        to {
            opacity: 1;
            transform: translateY(0);
        }
    }

    @media (max-width: 480px) {
        .card {
            padding: 20px;
        }

        .number {
            font-size: 48px;
        }
    }
</style>
