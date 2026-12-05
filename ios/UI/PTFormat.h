// PTFormat - German texts for dates, sizes, versions and devices, as every screen writes them.
#import <UIKit/UIKit.h>
#import "PTCatalog.h"

NS_ASSUME_NONNULL_BEGIN

// "5. Dez. 2026"
NSString *PTDateText(NSDate *_Nullable date);
// "vor 3 Std.", "gerade eben"
NSString *PTAgoText(NSDate *_Nullable date);
// "1,8 MB"
NSString *PTSizeText(long long bytes);
// "0.1 (12)"
NSString *PTVersionText(NSString *version, NSString *build);
// "noch 365 Tage", "noch 1 Tag", "läuft heute ab", "abgelaufen"
NSString *PTDaysLeftText(NSDate *date);
// whole days from now until date, rounded down (negative: past)
NSInteger PTDaysLeft(NSDate *date);
// "iPhone und iPad", "iPad", "iPhone" ("" when the package names none)
NSString *PTFamiliesText(PTApp *app);
// the SF Symbol of a device kind
NSString *PTDeviceSymbol(PTDeviceKind kind);

NS_ASSUME_NONNULL_END
