document.addEventListener('DOMContentLoaded', function() {
    const jobBoard = document.getElementById('job-board');
    
    // Function to handle job status updates
    function updateJobStatus(jobId, newStatus) {
        fetch(`/jobs/${jobId}/status`, {
            method: 'PUT',
            headers: {
                'Content-Type': 'application/json',
                'X-CSRF-Token': getCsrfToken() // Assuming CSRF protection is implemented
            },
            body: JSON.stringify({ status: newStatus })
        })
        .then(response => {
            if (!response.ok) {
                throw new Error('Network response was not ok');
            }
            return response.json();
        })
        .then(data => {
            // Update the job card in the UI
            const jobCard = document.getElementById(`job-${jobId}`);
            jobCard.dataset.status = newStatus;
            // Move the job card to the appropriate column
            moveJobCard(jobCard, newStatus);
        })
        .catch(error => {
            console.error('Error updating job status:', error);
        });
    }

    // Function to move job card to the correct column
    function moveJobCard(jobCard, status) {
        const targetColumn = document.getElementById(status);
        targetColumn.appendChild(jobCard);
    }

    // Function to handle media uploads
    function uploadMedia(jobId, mediaType, fileInput) {
        const formData = new FormData();
        formData.append(mediaType, fileInput.files[0]);

        fetch(`/jobs/${jobId}/upload`, {
            method: 'POST',
            body: formData
        })
        .then(response => {
            if (!response.ok) {
                throw new Error('Network response was not ok');
            }
            return response.json();
        })
        .then(data => {
            // Update job status based on media upload
            updateJobStatus(jobId, data.newStatus);
        })
        .catch(error => {
            console.error('Error uploading media:', error);
        });
    }

    // Event listeners for drag-and-drop functionality
    jobBoard.addEventListener('dragover', function(event) {
        event.preventDefault();
    });

    jobBoard.addEventListener('drop', function(event) {
        event.preventDefault();
        const jobId = event.dataTransfer.getData('text/plain');
        const newStatus = event.target.id; // Assuming the target is the new status column
        updateJobStatus(jobId, newStatus);
    });

    // Initialize HTMX for dynamic updates
    htmx.on('htmx:configRequest', function(evt) {
        evt.detail.headers['X-CSRF-Token'] = getCsrfToken(); // Assuming CSRF protection is implemented
    });
});