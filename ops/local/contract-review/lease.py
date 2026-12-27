"""Create minimal synthetic Word parts for the offline inspection fixture."""
from pathlib import Path
import sys
import zipfile

root = Path(sys.argv[1])
for name, clause in [('lease','Clause 5'), ('annex','Annex 2 row 4')]:
    for n, content in enumerate(['<w:r><w:t>Signing</w:t></w:r>',
        '<w:del><w:r><w:delText>Signing</w:delText></w:r></w:del>'
        '<w:ins><w:r><w:t>Handover</w:t></w:r></w:ins>']):
        with zipfile.ZipFile(root / f'{name}{n}.docx', 'w') as doc:
            doc.writestr('word/document.xml',
                '<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">'
                f'<w:body><w:p><w:r><w:t>{clause} </w:t></w:r>{content}</w:p></w:body></w:document>')
