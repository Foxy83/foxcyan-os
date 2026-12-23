%pre --erroronfail --log=/tmp/anacoda_custom_logs/detect_bitlocker.log
DOCS_QR=/tmp/detect_bitlocker_qr.png
IS_BITLOCKER=$(lsblk -o FSTYPE --json | jq '.blockdevices | map(select(.fstype == "BitLocker")) | . != []')
{ WARNING_MSG="$(</dev/stdin)"; } << 'WARNINGEOF'
<span size="x-large">Un disque Windows chiffré (BitLocker) est branché</span>

Il peut gêner l’installation. Le plus sûr :
    a) débranche ce disque ;
    b) ou désactive BitLocker dans Windows.

N’efface pas ce disque si tu tiens à ce qu’il contient.

Veux-tu continuer ?
WARNINGEOF

if [[ $IS_BITLOCKER =~ true ]]; then
    qrencode -o $DOCS_QR "https://www.wikihow.com/Turn-Off-BitLocker"
    _EXITLOCK=1
    _RETCODE=0
    _DIALOG_ATTEMPTS=0
    while [[ $_EXITLOCK -ne 0 ]]; do
        _DIALOG_ATTEMPTS=$((_DIALOG_ATTEMPTS + 1))
        if run0 --user=liveuser yad \
            --on-top \
            --timeout=10 \
            --image=$DOCS_QR \
            --text="$WARNING_MSG" \
            --button="Continuer":0 --button="Annuler":10; then
            _RETCODE=0
        else
            _RETCODE=$?
        fi
        case $_RETCODE in
            0) _EXITLOCK=0 ;;
            10) _EXITLOCK=0; pkill liveinst; pkill firefox; exit 0 ;;
            *)
                if [[ $_DIALOG_ATTEMPTS -ge 3 ]]; then
                    echo "BitLocker warning dialog failed after $_DIALOG_ATTEMPTS attempts (exit $_RETCODE); continuing installation." >&2
                    _EXITLOCK=0
                else
                    sleep 2
                fi
                ;;
        esac
    done
fi
%end
