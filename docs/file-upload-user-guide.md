# File Upload User Guide

This guide explains how to use the file upload feature in the Financial Record Manager application.

## Overview

The file upload feature allows you to attach supporting documents to your financial transactions. These documents can be images, PDFs, spreadsheets, or other relevant file types.

## Supported File Types

The following file types are supported:

- Images: `.jpg`, `.jpeg`, `.png`
- Documents: `.pdf`
- Spreadsheets: `.xlsx`, `.xls`, `.csv`

## Upload Process

### Step 1: Create a Transaction

Before uploading files, you need to create a transaction:

1. Navigate to the Transactions section
2. Click "Create New Transaction"
3. Fill in the transaction details
4. Click "Save" to create the transaction

### Step 2: Upload Files

Once you have created a transaction, you can upload supporting documents:

1. Open the transaction details
2. Click on the "Documents" tab
3. Click "Upload File"
4. Select the file from your computer
5. Click "Upload"

**Note**: You can only upload files to transactions with "pending" status. Once a transaction has been assigned to a recorder, you cannot upload additional files.

### Step 3: View Uploaded Files

After uploading, you can view all files attached to a transaction:

1. Open the transaction details
2. Click on the "Documents" tab
3. A list of all uploaded files will be displayed, showing:
   - File name
   - Upload date
   - File size
   - Processing status

### Step 4: Download Files

To download a file:

1. Open the transaction details
2. Click on the "Documents" tab
3. Find the file you want to download
4. Click the "Download" button

### Step 5: Delete Files

You can delete files that are no longer needed:

1. Open the transaction details
2. Click on the "Documents" tab
3. Find the file you want to delete
4. Click the "Delete" button

**Note**: Only transaction owners and administrators can delete files.

## Processing Files

Some files may be automatically processed to extract relevant financial information:

1. Upload a file as described above
2. The system will queue the file for processing
3. Once processing is complete, the status will change to "ready_for_recording"
4. A recorder can then review the file and record the transaction details

## File Status Indicators

Files can have the following status indicators:

- **Pending**: File has been uploaded but not yet processed
- **Processing**: File is currently being processed
- **Ready for Recording**: File is ready for a recorder to review
- **Failed**: File processing encountered an error

## Best Practices

1. **File Names**: Use descriptive file names
2. **File Types**: Upload files in their original format when possible
3. **File Size**: Keep file sizes reasonable (under 10MB per file)
4. **Multiple Files**: Upload all relevant documents for a transaction
5. **Clear Images**: Ensure images are clear and legible

## Troubleshooting

### Common Issues

1. **File Upload Fails**: 
   - Check that the file type is supported
   - Ensure the file is not too large
   - Verify that the transaction is still in "pending" status

2. **Cannot Delete File**:
   - Only the transaction owner and administrators can delete files
   - Files cannot be deleted once a transaction has been processed

3. **File Not Processing**:
   - Some file types may take longer to process
   - If the status remains "pending" for more than 15 minutes, contact support

### Getting Help

If you encounter any issues with file uploads, please contact our support team:

- Email: support@finance-manager.com
- Phone: 555-123-4567
- In-app support: Click the "Help" icon in the top-right corner

## Privacy and Security

All uploaded files are stored securely and are only accessible to authorized users:

- Transaction owners can access all files for their transactions
- Assigned recorders can access files for transactions assigned to them
- Assigned reviewers can access files for transactions they are reviewing
- System administrators can access all files

Files are encrypted during transmission and storage to ensure their security.
